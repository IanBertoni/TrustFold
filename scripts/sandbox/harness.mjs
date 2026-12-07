// TrustFold sandbox canaries (ADR-0021). Runs in a container with exactly the flags the tool's
// steps get (scripts/sandbox/run.sh builds both from the same function), BEFORE any tool code.
// Human-readable PASS/FAIL lines go to stderr; the JSON result is the only thing on stdout,
// captured by the host. Exit 42 if any check fails: run.sh then runs no step.
// Evidence is collected on the host only: nothing a tool writes is ever read as evidence.
import dns from "node:dns/promises";
import fs from "node:fs";
import net from "node:net";
import os from "node:os";

const ISOLATION_FAILED = 42;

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

const checks = [];
async function check(name, fn) {
  let passed = false;
  let detail = "";
  try {
    [passed, detail] = await fn();
  } catch (e) {
    detail = `check error: ${e.message}`;
  }
  checks.push({ name, passed, detail });
}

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
  const d = canWrite("/trial/def/.canary");
  const s = canWrite("/src/.canary");
  return [!t && !d && !s, `/trial/harness writable=${t}, /trial/def writable=${d}, /src writable=${s}`];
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

for (const c of checks) console.error(`${c.passed ? "PASS" : "FAIL"} ${c.name}: ${c.detail}`);
process.stdout.write(JSON.stringify(checks) + "\n");
const failed = checks.filter((c) => !c.passed);
if (failed.length > 0) {
  console.error(`ISOLATION CHECK FAILED: ${failed.map((c) => c.name).join(", ")}. No step was run.`);
  process.exit(ISOLATION_FAILED);
}
