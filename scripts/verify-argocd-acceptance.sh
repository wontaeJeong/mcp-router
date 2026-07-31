#!/usr/bin/env sh

context=${context:-}
work=${work:?}
source=${source:?}
tools=${tools:?}
router_digest=${router_digest:-}
admin_digest=${admin_digest:-}
mock_digest=${mock_digest:-}
git_digest=${git_digest:-}
p1_sha=${p1_sha:-}

preflight_images() {
  kubectl --context "$context" create namespace image-preflight >/dev/null
  for image in router admin-web mock-mcp git-daemon; do
    case "$image" in
      router) digest=$router_digest ;;
      admin-web) digest=$admin_digest ;;
      mock-mcp) digest=$mock_digest ;;
      git-daemon) digest=$git_digest ;;
    esac
    kubectl --context "$context" -n image-preflight create job "pull-$image" \
      --image="localhost:5001/mcp-router/$image@$digest" -- /bin/true >/dev/null
    kubectl --context "$context" -n image-preflight wait --for=condition=complete \
      --timeout=180s "job/pull-$image" >/dev/null
  done
}

bootstrap_platform() {
  rendered="$work/e2e.yaml"
  kubectl kustomize "$source/deploy/kustomize/overlays/e2e" >"$rendered"
  yq eval 'select(
    .kind == "Namespace" or
    (.kind == "Secret" and .metadata.name == "mcp-router-secrets") or
    (.kind == "ConfigMap" and .metadata.name == "keycloak-realm") or
    (.kind == "ServiceAccount" and .metadata.name == "e2e-platform") or
    ((.kind == "Deployment" or .kind == "Service") and
      (.metadata.name == "postgres" or .metadata.name == "keycloak"))
  )' "$rendered" | kubectl --context "$context" apply -f - >/dev/null
  kubectl --context "$context" -n mcp-router-e2e rollout status deployment/postgres --timeout=240s >/dev/null
  kubectl --context "$context" -n mcp-router-e2e rollout status deployment/keycloak --timeout=360s >/dev/null
  yq eval 'select(.kind == "Job" and .metadata.name == "keycloak-token-probe")' "$rendered" \
    | kubectl --context "$context" apply -f - >/dev/null
  kubectl --context "$context" -n mcp-router-e2e wait --for=condition=complete \
    --timeout=180s job/keycloak-token-probe >/dev/null
}

login_argocd() {
  server_port=$((20000 + $$ % 20000))
  kubectl --context "$context" -n argocd port-forward service/argocd-server \
    "$server_port:443" >"$work/port-forward.log" 2>&1 &
  port_forward_pid=$!
  export port_forward_pid
  for attempt in 1 2 3 4 5 6 7 8 9 10; do
    if curl --insecure --silent --fail "https://127.0.0.1:$server_port/healthz" >/dev/null; then
      break
    fi
    sleep 2
  done
  curl --insecure --silent --fail "https://127.0.0.1:$server_port/healthz" >/dev/null || fail 'Argo CD port-forward did not become ready'
  password=$(kubectl --context "$context" -n argocd get secret argocd-initial-admin-secret \
    -o jsonpath='{.data.password}' | base64 --decode)
  HOME="$work/home" "$tools/argocd" login "127.0.0.1:$server_port" \
    --username admin --password "$password" --insecure --grpc-web >/dev/null
  unset password
}

argocd_cli() {
  HOME="$work/home" "$tools/argocd" --server "127.0.0.1:$server_port" \
    --insecure --grpc-web "$@"
}

sync_initial_revision() {
  kubectl --context "$context" apply -f "$source/deploy/argocd/project.yaml" >/dev/null
  kubectl --context "$context" apply -f "$source/deploy/argocd/application-e2e.yaml" >/dev/null
  argocd_cli app sync mcp-router-e2e --prune --timeout 600 >/dev/null
  argocd_cli app wait mcp-router-e2e --sync --health --timeout 600 >/dev/null
  argocd_cli app get mcp-router-e2e -o json | jq -e '
    .status.operationState.phase == "Succeeded" and
    any(.status.operationState.syncResult.resources[]?;
      .kind == "Job" and .name == "router-migrate" and .hookPhase == "Succeeded")
  ' >/dev/null || fail 'successful PreSync migration evidence is missing'
  for deployment in router admin-web mock-mcp; do
    kubectl --context "$context" -n mcp-router-e2e rollout status \
      "deployment/$deployment" --timeout=300s >/dev/null
  done
}

verify_self_heal() {
  kubectl --context "$context" -n mcp-router-e2e patch deployment/router \
    --type merge -p '{"spec":{"replicas":2}}' >/dev/null
  attempt=0
  while [ "$attempt" -lt 12 ]; do
    attempt=$((attempt + 1))
    replicas=$(kubectl --context "$context" -n mcp-router-e2e get deployment/router -o jsonpath='{.spec.replicas}')
    [ "$replicas" = 1 ] && return
    sleep 5
  done
  fail 'Argo CD did not self-heal deployment drift'
}

create_failure_revision() {
  patch="$source/deploy/kustomize/overlays/e2e/e2e-patch.yaml"
  cat >>"$patch" <<'EOF'
---
apiVersion: batch/v1
kind: Job
metadata:
  name: router-migrate
spec:
  template:
    spec:
      containers:
        - name: migrate
          args: [fail-migration]
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: router
spec:
  replicas: 2
EOF
  git -C "$source" add deploy/kustomize/overlays/e2e
  git -C "$source" commit -q -m 'test: prove migration blocks rollout'
  failure_sha=$(git -C "$source" rev-parse HEAD)
  git -C "$source" push -q acceptance HEAD:refs/heads/main
}

verify_failure_and_rollback() {
  argocd_cli app set mcp-router-e2e --sync-policy none >/dev/null
  argocd_cli app set mcp-router-e2e --revision "$failure_sha" >/dev/null
  if argocd_cli app sync mcp-router-e2e --prune --timeout 180 >/dev/null 2>&1; then
    fail 'migration failure unexpectedly allowed sync'
  fi
  failure_state=$(argocd_cli app get mcp-router-e2e -o json)
  failure_operation_phase=$(printf '%s' "$failure_state" | jq -r '.status.operationState.phase')
  failure_hook_phase=$(printf '%s' "$failure_state" | jq -r '
    [.status.operationState.syncResult.resources[]? |
      select(.kind == "Job" and .name == "router-migrate") | .hookPhase][0] // ""')
  [ "$failure_operation_phase" = Failed ] || fail 'migration failure did not reach terminal Failed operation phase'
  [ "$failure_hook_phase" = Failed ] || fail 'migration hook did not reach terminal Failed phase'
  deployed_replicas=$(kubectl --context "$context" -n mcp-router-e2e get deployment/router \
    -o jsonpath='{.spec.replicas}')
  [ "$deployed_replicas" = 1 ] || fail 'failed migration changed the Router rollout'
  argocd_cli app set mcp-router-e2e --revision "$p1_sha" >/dev/null
  argocd_cli app sync mcp-router-e2e --prune --timeout 600 >/dev/null
  argocd_cli app wait mcp-router-e2e --sync --health --timeout 600 >/dev/null
  revision=$(argocd_cli app get mcp-router-e2e -o json | jq -r '.status.sync.revision')
  [ "$revision" = "$p1_sha" ] || fail 'rollback did not restore the P1 release revision'
}
