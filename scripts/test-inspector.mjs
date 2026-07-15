import { chmodSync, readFileSync, writeFileSync } from "node:fs";

const endpoint = "http://127.0.0.1:8080/mock/mcp";
const evidencePath = ".omo/evidence/task-6d-complete-prd-delivery.json";
const token = requiredEnvironment("MCP_INSPECTOR_TOKEN");

const expectedSchemas = [
  {
    name: "get_weather",
    inputSchema: {
      type: "object",
      properties: {
        city: { type: "string", minLength: 1 },
        unit: { type: "string", enum: ["celsius", "fahrenheit"] },
        requester_loginid: { type: "string", minLength: 1 },
        router_source: { type: "string", minLength: 1 },
      },
      required: ["city", "unit"],
      $schema: "http://json-schema.org/draft-07/schema#",
    },
  },
  {
    name: "echo_arguments",
    inputSchema: { type: "object", properties: {} },
  },
  {
    name: "slow_weather",
    inputSchema: {
      type: "object",
      properties: {
        city: { type: "string", minLength: 1 },
        unit: { type: "string", enum: ["celsius", "fahrenheit"] },
        requester_loginid: { type: "string", minLength: 1 },
        router_source: { type: "string", minLength: 1 },
        delay_ms: {
          default: 1000,
          type: "integer",
          minimum: 0,
          maximum: 60000,
        },
      },
      required: ["city", "unit"],
      $schema: "http://json-schema.org/draft-07/schema#",
    },
  },
];

function requiredEnvironment(name) {
  const value = process.env[name];
  if (value === undefined || value === "") {
    throw new TypeError(`required environment is unavailable: ${name}`);
  }
  return value;
}

function readInspectorOutput(name) {
  return JSON.parse(readFileSync(requiredEnvironment(name), "utf8"));
}

async function parseMcpResponse(response) {
  const source = await response.text();
  const data = source.match(/^data: (.+)$/m)?.[1];
  return JSON.parse(data ?? source);
}

function assert(condition, message) {
  if (!condition) {
    throw new TypeError(message);
  }
}

async function runProbes() {
  const initializeResponse = await fetch(endpoint, {
    method: "POST",
    headers: {
      accept: "application/json, text/event-stream",
      authorization: `Bearer ${token}`,
      "content-type": "application/json",
    },
    body: JSON.stringify({
      jsonrpc: "2.0",
      id: 1,
      method: "initialize",
      params: {
        protocolVersion: "2025-11-25",
        capabilities: {},
        clientInfo: { name: "mcp-router-inspector-acceptance", version: "1.0.0" },
      },
    }),
  });
  assert(initializeResponse.status === 200, `initialize probe returned ${initializeResponse.status}`);
  const initialize = await parseMcpResponse(initializeResponse);
  assert(initialize.result?.protocolVersion === "2025-11-25", "protocol negotiation was unexpected");
  assert(initialize.result?.capabilities?.tools?.listChanged === true, "tools capability was not negotiated");
  assert(initialize.result?.serverInfo?.name === "mcp-router-mock", "server identity was unexpected");

  const missingTokenResponse = await fetch(endpoint, {
    method: "POST",
    headers: {
      accept: "application/json, text/event-stream",
      "content-type": "application/json",
    },
    body: JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/list" }),
  });
  assert(missingTokenResponse.status === 401, `missing token returned ${missingTokenResponse.status}`);

  writeFileSync(
    requiredEnvironment("MCP_INSPECTOR_PROBE_FILE"),
    `${JSON.stringify({
      initializeStatus: initializeResponse.status,
      protocolVersion: initialize.result.protocolVersion,
      toolsCapability: initialize.result.capabilities.tools.listChanged,
      serverName: initialize.result.serverInfo.name,
      missingTokenStatus: missingTokenResponse.status,
    })}\n`,
    { mode: 0o600 },
  );
}

async function main() {
  const probe = JSON.parse(readFileSync(requiredEnvironment("MCP_INSPECTOR_PROBE_FILE"), "utf8"));

  const list = readInspectorOutput("MCP_INSPECTOR_LIST_FILE");
  const tools = list.tools;
  assert(Array.isArray(tools), "Inspector tools/list output was invalid");
  const schemas = tools.map(({ name, inputSchema }) => ({ name, inputSchema }));
  assert(JSON.stringify(schemas) === JSON.stringify(expectedSchemas), "Inspector tool names or schemas were unexpected");

  const call = readInspectorOutput("MCP_INSPECTOR_CALL_FILE");
  const callText = call.content?.[0]?.text;
  assert(typeof callText === "string", "Inspector tool call lacked text content");
  const weather = JSON.parse(callText);
  assert(weather.city === "Seoul" && weather.unit === "celsius", "tool arguments were not preserved");
  assert(weather.requester_loginid === "dev-user", "seeded login rewrite was not observed");
  assert(weather.router_source === "mcp-router", "seeded source rewrite was not observed");
  assert(weather.condition === "sunny" && weather.temperature === 21, "weather result was unexpected");

  const invalidTool = readInspectorOutput("MCP_INSPECTOR_ERROR_FILE");
  const invalidText = invalidTool.content?.[0]?.text;
  assert(invalidTool.isError === true, "invalid tool was not returned as an MCP error result");
  assert(invalidText === "MCP error -32602: Tool invalid_tool not found", "invalid tool error was unexpected");

  const evidence = {
    task: "6D",
    inspectorVersion: "0.22.0",
    endpointPath: "/mock/mcp",
    checks: {
      initializeProbe: {
        status: probe.initializeStatus,
        protocolVersion: probe.protocolVersion,
        toolsCapability: probe.toolsCapability,
        serverName: probe.serverName,
      },
      inspectorToolsList: {
        count: tools.length,
        names: tools.map((tool) => tool.name),
        schemasExact: true,
      },
      inspectorSeededRewrite: {
        success: call.isError !== true,
        loginidInjected: true,
        sourceInjected: true,
        argumentsPreserved: true,
      },
      inspectorInvalidTool: { isError: true, errorCode: -32602 },
      missingTokenProbe: { status: probe.missingTokenStatus },
    },
  };
  writeFileSync(evidencePath, `${JSON.stringify(evidence, null, 2)}\n`, { mode: 0o600 });
  chmodSync(evidencePath, 0o600);
  process.stdout.write("official Inspector acceptance passed\n");
}

const action = process.argv[2] === "--probe" ? runProbes : main;
action().catch((error) => {
  const message = error instanceof Error ? error.message : "unknown failure";
  process.stderr.write(`official Inspector acceptance failed: ${message}\n`);
  process.exitCode = 1;
});
