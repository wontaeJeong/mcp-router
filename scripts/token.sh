#!/usr/bin/env sh
set -eu

user="${USER:-}"

case "$user" in
  dev-admin)
    password='local-development-only-admin-password'
    ;;
  dev-user)
    password='local-development-only-user-password'
    ;;
  *)
    printf '%s\n' 'USER must be exactly dev-admin or dev-user' >&2
    exit 2
    ;;
esac

printf '%s\n' 'requesting local ID token' >&2
token="$(curl --fail --silent --show-error \
  --request POST \
  --data-urlencode 'grant_type=password' \
  --data-urlencode 'client_id=mcp-inspector-dev' \
  --data-urlencode "username=$user" \
  --data-urlencode "password=$password" \
  --data-urlencode 'scope=openid' \
  'http://keycloak.localhost:8180/realms/mcp-router-local/protocol/openid-connect/token' \
  | node -e '
    let body = "";
    process.stdin.setEncoding("utf8");
    process.stdin.on("data", (chunk) => { body += chunk; });
    process.stdin.on("end", () => {
      let response;
      try {
        response = JSON.parse(body);
      } catch (error) {
        if (error instanceof SyntaxError) {
          process.stderr.write("token response did not contain an ID token\\n");
          process.exitCode = 1;
          return;
        }
        throw error;
      }
      if (typeof response.id_token !== "string" || response.id_token.length === 0) {
        process.stderr.write("token response did not contain an ID token\\n");
        process.exitCode = 1;
        return;
      }
      process.stdout.write(response.id_token);
    });
  ')"

printf '%s\n' "$token"
