import { createApp } from "./server.js";

const rawPort = process.env.MOCK_MCP_PORT ?? "3000";
const port = Number.parseInt(rawPort, 10);

if (!Number.isSafeInteger(port) || port < 1 || port > 65_535) {
  throw new RangeError("MOCK_MCP_PORT must be a valid TCP port");
}

createApp().listen(port, "0.0.0.0", () => {
  process.stdout.write(`mock-mcp listening on port ${port}\n`);
});
