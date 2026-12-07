// Minimal stdio MCP server written by TrustFold (not third-party code), used as the target
// that the inspector's CLI connects to inside the sandbox. Newline-delimited JSON-RPC 2.0;
// one tool, `echo`, that returns its `text` argument. Deterministic output, no network.
import readline from "node:readline";

const send = (msg) => process.stdout.write(JSON.stringify({ jsonrpc: "2.0", ...msg }) + "\n");

const tools = [
  {
    name: "echo",
    description: "Returns the given text unchanged.",
    inputSchema: { type: "object", properties: { text: { type: "string" } }, required: ["text"] },
  },
];

readline.createInterface({ input: process.stdin }).on("line", (line) => {
  let req;
  try {
    req = JSON.parse(line);
  } catch {
    return send({ id: null, error: { code: -32700, message: "Parse error" } });
  }
  if (req.id === undefined) return; // notifications (e.g. notifications/initialized) get no reply
  switch (req.method) {
    case "initialize":
      return send({
        id: req.id,
        result: {
          protocolVersion: req.params?.protocolVersion ?? "2025-06-18",
          capabilities: { tools: {} },
          serverInfo: { name: "trustfold-echo", version: "1.0.0" },
        },
      });
    case "ping":
      return send({ id: req.id, result: {} });
    case "tools/list":
      return send({ id: req.id, result: { tools } });
    case "tools/call":
      if (req.params?.name !== "echo") {
        return send({ id: req.id, error: { code: -32602, message: `Unknown tool: ${req.params?.name}` } });
      }
      return send({ id: req.id, result: { content: [{ type: "text", text: String(req.params.arguments?.text ?? "") }] } });
    default:
      return send({ id: req.id, error: { code: -32601, message: `Method not found: ${req.method}` } });
  }
});
