// TrustFold sandbox harness (ADR-0021). Runs INSIDE the run container, as its first and only
// process: isolation canaries first; tool steps only if every canary passes (fail closed).
// Writes /out/isolation.json, /out/steps.json and /out/steps/<i>.stdout|.stderr.
// Usage: node /trial/harness/harness.mjs [--canary-only]
import { spawnSync } from "node:child_process";
import dns from "node:dns/promises";
import fs from "node:fs";
import net from "node:net";
import os from "node:os";

const ISOLATION_FAILED = 42;
const out = (p) => `/out/${p}`;

function canWrite(path) {
  try {
    fs.writeFileSync(path, "x");
    fs.rmSync(path);
    return true;
  } catch {
    return false;
  }
}

function tcpBlocked(host, port) {
  return new Promise((resolve) => {
    const s = net.connect({ host, port, timeout: 3000 });
    s.on("connect", () => (s.destroy(), resolve(false)));
    s.on("timeout", () => (s.destroy(), resolve(true)));
    s.on("error", () => resolve(true));
  });
}

function procStatus(field) {
  const line = fs.readFileSync("/proc/self/status", "utf8").split("\n").find((l) => l.startsWith(field + ":"));
  return line ? line.split(":")[1].trim() : "";
}

async function canaries() {
  const checks = [];
  const check = async (name, fn) => {
    let passed = false;
    let detail = "";
    try {
      [passed, detail] = await fn();
    } catch (e) {
      detail = `check error: ${e.message}`;
    }
    checks.push({ name, passed, detail });
  };
  await check("network-tcp", async () => {
    const pub = await tcpBlocked("1.1.1.1", 443);
    const meta = await tcpBlocked("169.254.169.254", 80);
    return [pub && meta, `1.1.1.1:443 blocked=${pub}, 169.254.169.254:80 blocked=${meta}`];
  });
  await check("network-dns", async () => {
    try {
      await dns.lookup("github.com");
      return [false, "github.com resolved"];
    } catch (e) {
      return [true, `lookup failed (${e.code})`];
    }
  });
  await check("network-interfaces", async () => {
    const ifs = Object.keys(os.networkInterfaces()).sort();
    return [ifs.length === 1 && ifs[0] === "lo", `interfaces: ${ifs.join(",")}`];
  });
  await check("disk-root-readonly", async () => {
    // Check the mount option, not only the write: a non-root user cannot write to / anyway,
    // so a missing --read-only would otherwise go unnoticed.
    const root = fs.readFileSync("/proc/self/mounts", "utf8").split("\n").map((l) => l.split(" ")).find((f) => f[1] === "/");
    const ro = !!root && root[3].split(",").includes("ro");
    return [ro && !canWrite("/canary"), `/ mounted ${root ? root[3].split(",")[0] : "?"}`];
  });
  await check("disk-mounts-readonly", async () => {
    const t = canWrite("/trial/harness/.canary");
    const s = canWrite("/src/.canary");
    return [!t && !s, `/trial writable=${t}, /src writable=${s}`];
  });
  await check("disk-scratch-writable", async () => {
    const w = canWrite("/work/.canary") && canWrite("/tmp/.canary");
    return [w, "/work and /tmp must be writable"];
  });
  await check("disk-host-hidden", async () => {
    const seen = ["/home/runner", "/github", "/var/run/docker.sock", "/run/docker.sock"].filter((p) => fs.existsSync(p));
    return [seen.length === 0, seen.length ? `visible: ${seen.join(",")}` : "no host paths or docker socket"];
  });
  await check("privileges", async () => {
    const uid = process.getuid();
    const cap = procStatus("CapEff");
    const nnp = procStatus("NoNewPrivs");
    return [uid !== 0 && /^0+$/.test(cap) && nnp === "1", `uid=${uid} CapEff=${cap} NoNewPrivs=${nnp}`];
  });
  await check("secrets", async () => {
    const leaked = Object.keys(process.env).filter((k) => /^(GITHUB_|ACTIONS_|RUNNER_)/.test(k) || /TOKEN|SECRET|PASSWORD/i.test(k));
    return [leaked.length === 0, leaked.length ? `env: ${leaked.join(",")}` : "no CI or secret-like variables"];
  });
  await check("resources-pids", async () => {
    const v = fs.readFileSync("/sys/fs/cgroup/pids.max", "utf8").trim();
    return [v !== "max", `pids.max=${v}`];
  });
  return checks;
}

function runSteps(def) {
  fs.cpSync("/src", "/work/src", { recursive: true });
  fs.mkdirSync("/work/home", { recursive: true });
  fs.mkdirSync(out("steps"), { recursive: true });
  const results = [];
  def.steps.forEach((step, i) => {
    const t0 = Date.now();
    const r = spawnSync(step.argv[0], step.argv.slice(1), {
      cwd: `/work/src/${step.cwd ?? "."}`,
      env: { PATH: process.env.PATH, HOME: "/work/home", CI: "true", NO_COLOR: "1", NPM_CONFIG_UPDATE_NOTIFIER: "false" },
      timeout: (step.timeout_s ?? 120) * 1000,
      maxBuffer: 64 * 1024 * 1024,
    });
    fs.writeFileSync(out(`steps/${i}.stdout`), r.stdout ?? "");
    fs.writeFileSync(out(`steps/${i}.stderr`), r.stderr ?? "");
    results.push({ exit_code: r.status ?? -1, signal: r.signal ?? null, duration_ms: Date.now() - t0 });
    console.log(`step ${i} ${step.name}: exit ${r.status} (${Date.now() - t0} ms)`);
  });
  fs.writeFileSync(out("steps.json"), JSON.stringify(results));
}

const checks = await canaries();
fs.writeFileSync(out("isolation.json"), JSON.stringify(checks));
const failed = checks.filter((c) => !c.passed);
for (const c of checks) console.log(`${c.passed ? "PASS" : "FAIL"} ${c.name}: ${c.detail}`);
if (failed.length > 0) {
  console.error(`ISOLATION CHECK FAILED: ${failed.map((c) => c.name).join(", ")}. The trial did not run.`);
  process.exit(ISOLATION_FAILED);
}
if (process.argv.includes("--canary-only")) process.exit(0);
runSteps(JSON.parse(fs.readFileSync("/trial/def/definition.json", "utf8")));
