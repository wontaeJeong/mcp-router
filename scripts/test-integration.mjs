import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";
import { request as httpRequest } from "node:http";

const router = "http://127.0.0.1:8080";
const mcpRouter = router;
const keycloak = "http://keycloak.localhost:8180";
const evidencePath = ".omo/evidence/task-7-oidc-claim-rewrite.json";
const routeID = "d3a22be1-c9f7-4b0b-9e4d-10bdc42e0a01";

const evidence = { task: 7, checks: {} };
const record = (name, value) => {
  evidence.checks[name] = value;
};
const fail = (message) => {
  throw new Error(message);
};
const hash = (value) => createHash("sha256").update(value).digest("hex");
const canonicalJSON = (value) => Array.isArray(value) ? value.map(canonicalJSON) : value !== null && typeof value === "object" ? Object.fromEntries(Object.keys(value).sort().map((key) => [key, canonicalJSON(value[key])])) : value;
const parseJSON = async (response) => JSON.parse(await response.text());
const parseMCP = async (response) => {
  const source = await response.text();
  const data = source.match(/^data: (.+)$/m)?.[1];
  return JSON.parse(data ?? source);
};
const readSanitizedErrorCode = async (response, check) => {
  const source = await response.text();
  const code = source.trim().replaceAll(" ", "_");
  if (response.status !== 400 || code !== "invalid_request_body") {
    fail(`${check} did not return the expected sanitized error code`);
  }
  return code;
};
const localhostRequest = (url, cookie) => new Promise((resolve, reject) => {
  const request = httpRequest({ hostname: "localhost", family: 4, port: 8080, path: `${url.pathname}${url.search}`, headers: cookie ? { cookie } : {} }, (response) => {
    const chunks = [];
    response.on("data", (chunk) => chunks.push(chunk));
    response.on("end", () => resolve({ status: response.statusCode ?? 0, body: Buffer.concat(chunks).toString("utf8"), cookies: response.headers["set-cookie"] ?? [] }));
  });
  request.on("error", reject);
  request.end();
});

function sql(statement) {
  execFileSync("docker", ["compose", "exec", "-T", "postgres", "psql", "-v", "ON_ERROR_STOP=1", "-U", "mcp_router", "-d", "mcp_router", "-c", statement], { stdio: "ignore" });
}

function seedRules() {
  sql(`UPDATE mcp_routes SET upstream_url = 'http://mock-gateway:3001/mcp' WHERE id = '${routeID}';
DELETE FROM rewrite_rules WHERE route_id = '${routeID}';
INSERT INTO rewrite_rules (id, route_id, name, enabled, priority, match_method, match_name, operations) VALUES
('d3a22be1-c9f7-4b0b-9e4d-10bdc42e0a11', '${routeID}', 'typed claims and delete', true, 10, 'tools/call', 'echo_arguments', $$[{"op":"delete","path":"/params/arguments/delete_me"},{"op":"set","path":"/params/arguments/loginid","value":"\${identity.loginid}"},{"op":"set","path":"/params/arguments/groups","value":"\${identity.groups}"},{"op":"set","path":"/params/arguments/department","value":"\${claims.department}"},{"op":"set","path":"/params/arguments/employee","value":"\${claims.employee_id}"}]$$::jsonb),
('d3a22be1-c9f7-4b0b-9e4d-10bdc42e0a12', '${routeID}', 'replace body', true, 20, 'tools/call', 'get_weather', $$[{"op":"replace_body","path":"","value":{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"echo_arguments","arguments":{"replaced":true}}}}]$$::jsonb),
('d3a22be1-c9f7-4b0b-9e4d-10bdc42e0a13', '${routeID}', 'denied claim fails', true, 30, 'tools/call', 'slow_weather', $$[{"op":"set","path":"/params/arguments/department","value":"\${claims.session_state}"}]$$::jsonb),
('d3a22be1-c9f7-4b0b-9e4d-10bdc42e0a14', '${routeID}', 'missing claim fails', true, 40, 'tools/list', NULL, $$[{"op":"set","path":"/params/marker","value":"\${claims.absent}"}]$$::jsonb);`);
}

function createWrongAudienceClient() {
  const username = process.env.KEYCLOAK_ADMIN;
  const password = process.env.KEYCLOAK_ADMIN_PASSWORD;
  if (!username || !password) fail("generated Keycloak bootstrap credentials are unavailable");
  try {
    execFileSync("docker", ["compose", "exec", "-T", "-e", "KC_CLI_PASSWORD", "keycloak", "/opt/keycloak/bin/kcadm.sh", "config", "credentials", "--config", "/tmp/mcp-router-kcadm.config", "--server", "http://localhost:8080", "--realm", "master", "--user", username], { env: { ...process.env, KC_CLI_PASSWORD: password }, stdio: "ignore" });
    execFileSync("docker", ["compose", "exec", "-T", "keycloak", "/opt/keycloak/bin/kcadm.sh", "create", "clients", "--config", "/tmp/mcp-router-kcadm.config", "-r", "mcp-router-local", "-s", "clientId=mcp-router-wrong-audience", "-s", "enabled=true", "-s", "publicClient=true", "-s", "directAccessGrantsEnabled=true", "-s", "standardFlowEnabled=false"], { stdio: "ignore" });
  } catch {
    fail("Keycloak wrong-audience client bootstrap failed");
  }
}

async function token(clientID = "mcp-inspector-dev") {
  const response = await fetch(`${keycloak}/realms/mcp-router-local/protocol/openid-connect/token`, {
    method: "POST",
    headers: { "content-type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({ grant_type: "password", client_id: clientID, username: "dev-user", password: "local-development-only-user-password", scope: "openid" }),
  });
  if (!response.ok) fail("local token request failed");
  const body = await parseJSON(response);
  if (typeof body.id_token !== "string") fail("local token response lacked an ID token");
  return body.id_token;
}

function body(method, arguments_) {
  return JSON.stringify({ jsonrpc: "2.0", id: 1, method: "tools/call", params: { name: method, arguments: arguments_ } });
}

async function mcp(tokenValue, payload, authorization = true) {
  return fetch(`${mcpRouter}/mock/mcp`, { method: "POST", headers: { accept: "application/json, text/event-stream", "content-type": "application/json", ...(authorization ? { authorization: `Bearer ${tokenValue}` } : {}) }, body: payload });
}

function decodedMcpArguments(response) {
  const text = response.result.content[0]?.text;
  if (typeof text !== "string") fail("Mock response did not contain text content");
  return JSON.parse(text);
}

async function observation() {
  const response = await fetch("http://127.0.0.1:3000/local-test/observation");
  if (!response.ok) fail("Mock did not record upstream request");
  return parseJSON(response);
}

async function adminSession(username) {
  const cookies = new Map();
  const request = async (url, options = {}) => {
    const response = await fetch(url, { ...options, redirect: "manual", headers: { ...(options.headers ?? {}), ...(cookies.size === 0 ? {} : { cookie: [...cookies].map(([name, value]) => `${name}=${value}`).join("; ") }) } });
    for (const item of response.headers.getSetCookie()) {
      const [pair] = item.split(";", 1);
      const [name, value] = pair.split("=", 2);
      if (name && value) cookies.set(name, value);
    }
    return response;
  };
  let response = await request(`${router}/admin/login`);
  const loginURL = new URL(response.headers.get("location") ?? "", router);
  response = await request(loginURL);
  const page = await response.text();
  const action = page.match(/<form[^>]+action=["']([^"']+)/i)?.[1];
  const execution = page.match(/name=["']execution["'] value=["']([^"']+)/i)?.[1];
  if (!action) {
    record("adminLoginForm", { status: response.status, hasAction: false });
    fail("Keycloak login form was unavailable");
  }
  const password = username === "dev-admin" ? "local-development-only-admin-password" : "local-development-only-user-password";
  response = await request(new URL(action.replace(/&amp;/g, "&"), loginURL), { method: "POST", headers: { "content-type": "application/x-www-form-urlencoded" }, body: new URLSearchParams({ username, password, credentialId: "", ...(execution ? { execution } : {}) }) });
  const callback = response.headers.get("location");
  if (!callback) fail("Keycloak did not issue an authorization redirect");
  const callbackURL = new URL(callback, keycloak);
  record("adminAuthorization", { hasCode: callbackURL.searchParams.has("code"), hasState: callbackURL.searchParams.has("state") });
  const callbackResponse = await localhostRequest(callbackURL, [...cookies].map(([name, value]) => `${name}=${value}`).join("; "));
  for (const item of callbackResponse.cookies) {
    const [pair] = item.split(";", 1);
    const [name, value] = pair.split("=", 2);
    if (name && value) cookies.set(name, value);
  }
  const hasAdminCookie = [...cookies.keys()].some((name) => name === "mcp-router-admin-local");
  if (username === "dev-user" && callbackResponse.status === 403 && !hasAdminCookie) {
    return { denied: true };
  }
  if (callbackResponse.status !== 302 || !hasAdminCookie) {
    const callbackBody = JSON.parse(callbackResponse.body);
    record("adminCallback", { status: callbackResponse.status, sessionCreated: hasAdminCookie, errorCode: typeof callbackBody.title === "string" ? callbackBody.title.replaceAll(" ", "_") : "callback_failed" });
    fail("Router did not create an admin session");
  }
  const me = await request(`${router}/api/v1/me`);
  if (!me.ok) fail("admin session could not access its identity");
  const identity = await parseJSON(me);
  if (typeof identity.csrfToken !== "string") fail("admin session did not provide CSRF token");
  return { request, csrf: identity.csrfToken };
}

async function main() {
  seedRules();
  createWrongAudienceClient();
  const valid = await token();
  const noToken = await mcp(valid, body("echo_arguments", {}), false);
  record("noToken", { status: noToken.status });
  if (noToken.status !== 401) fail("missing token did not return 401");
  const malformed = await mcp("malformed", body("echo_arguments", {}));
  record("malformedToken", { status: malformed.status });
  if (malformed.status !== 401) fail("malformed token did not return 401");
  const wrongAudience = await token("mcp-router-wrong-audience");
  const wrongAudienceResponse = await mcp(wrongAudience, body("echo_arguments", {}));
  record("wrongAudience", { status: wrongAudienceResponse.status });
  if (wrongAudienceResponse.status !== 401) fail("wrong-audience token did not return 401");

  const original = body("echo_arguments", { delete_me: true, retained: 1 });
  const proxied = await mcp(valid, original);
  if (!proxied.ok) {
    record("typedClaimRewrite", { status: proxied.status, errorCode: "valid_rewrite_failed" });
    fail("valid claim rewrite request failed");
  }
  const proxiedBody = await parseMCP(proxied);
  const arguments_ = decodedMcpArguments(proxiedBody);
  const typesCorrect = typeof arguments_.loginid === "string" && Array.isArray(arguments_.groups) && typeof arguments_.department === "string" && typeof arguments_.employee === "string" && !("delete_me" in arguments_);
  record("typedClaimRewrite", { status: proxied.status, bodyHash: hash(JSON.stringify(proxiedBody)), typesCorrect });
  if (!typesCorrect) fail("typed claim rewrite did not preserve required types or delete effect");
  const observed = await observation();
  const authorizationAbsent = observed.authorizationPresent === false;
  const trustedHeadersCorrect = ["routerSubjectPresent", "routerLoginIdPresent", "routerGroupsPresent", "routerIssuerPresent", "routerRequestIdPresent"].every((name) => observed[name] === true);
  record("headerPolicy", { authorizationAbsent, trustedHeadersCorrect });
  if (!authorizationAbsent || !trustedHeadersCorrect) fail("upstream header policy was not enforced");

  const replacement = await mcp(valid, body("get_weather", { city: "ignored", unit: "celsius" }));
  if (!replacement.ok) fail("replace body request failed");
  const replacementBody = await parseMCP(replacement);
  const replaceCorrect = decodedMcpArguments(replacementBody).replaced === true;
  record("replaceBody", { status: replacement.status, bodyHash: hash(JSON.stringify(replacementBody)), replaceCorrect });
  if (!replaceCorrect) fail("replace body effect was not observed");
  await observation();

  const admin = await adminSession("dev-admin");
  const previewInput = { identity: { sub: "local-subject", loginid: "dev-user", issuer: "local", groups: ["mcp-router-users"], claims: { department: "engineering", employee_id: "local-employee-1001" } }, body: JSON.parse(original) };
  const preview = await admin.request(`${router}/api/v1/mcps/${routeID}/rewrite-preview`, { method: "POST", headers: { "content-type": "application/json", "x-csrf-token": admin.csrf, origin: router }, body: JSON.stringify(previewInput) });
  if (!preview.ok) fail("admin preview failed");
  const previewBody = await parseJSON(preview);
  const parity = JSON.stringify(canonicalJSON(previewBody.after)) === JSON.stringify(canonicalJSON({ jsonrpc: "2.0", id: 1, method: "tools/call", params: { name: "echo_arguments", arguments: arguments_ } }));
  record("previewParity", { status: preview.status, bodyHash: hash(JSON.stringify(previewBody.after)), parity });
  if (!parity) fail("preview output did not equal Mock-received rewrite body");

  const denied = await mcp(valid, body("slow_weather", { city: "Seoul", unit: "celsius", delay_ms: 0 }));
  const deniedCode = await readSanitizedErrorCode(denied, "denied claim");
  record("deniedClaim", { status: denied.status, errorCode: deniedCode });
  const missing = await mcp(valid, JSON.stringify({ jsonrpc: "2.0", id: 2, method: "tools/list", params: {} }));
  const missingCode = await readSanitizedErrorCode(missing, "missing claim");
  record("missingClaim", { status: missing.status, errorCode: missingCode });

  const nonAdminSession = await adminSession("dev-user");
  record("nonAdminCrud", { status: nonAdminSession.denied ? 403 : 500 });
  if (!nonAdminSession.denied) fail("non-admin CRUD access was not denied");
  writeFileSync(evidencePath, `${JSON.stringify(evidence, null, 2)}\n`, { mode: 0o600 });
}

main().catch((error) => {
  record("failure", { errorCode: error instanceof Error ? error.message : "integration_failure" });
  writeFileSync(evidencePath, `${JSON.stringify(evidence, null, 2)}\n`, { mode: 0o600 });
  process.exitCode = 1;
});
