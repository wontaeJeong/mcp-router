#!/usr/bin/env sh
set -eu

rendered_dir=${1:?usage: verify-policy.sh RENDERED_DIRECTORY}
root=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
e2e_namespace=mcp-router-e2e
e2e_issuer=http://keycloak.mcp-router-e2e.svc.cluster.local:8080/realms/mcp-router-local
trusted_proxy_placeholder=REPLACE_WITH_INGRESS_PROXY_CIDRS
command -v yq >/dev/null 2>&1 || { printf '%s\n' 'yq v4 is required' >&2; exit 69; }
command -v jq >/dev/null 2>&1 || { printf '%s\n' 'jq is required' >&2; exit 69; }

fail() {
  printf 'policy failure: %s\n' "$1" >&2
  exit 1
}

expected_e2e_realm=$("$root/generate-e2e-realm.sh" | jq -S -c .)
application_namespace=$(yq '.spec.destination.namespace' "$root/../argocd/application-e2e.yaml")
[ "$application_namespace" = "$e2e_namespace" ] || fail 'Argo CD e2e Application targets the wrong namespace'
project_namespace_count=$(namespace="$e2e_namespace" yq '[.spec.destinations[] | select(.namespace == strenv(namespace))] | length' "$root/../argocd/project.yaml")
[ "$project_namespace_count" -eq 1 ] || fail 'Argo CD AppProject does not allow the exact e2e namespace'

for environment in dev staging production e2e; do
  manifest="$rendered_dir/$environment.yaml"
  [ -s "$manifest" ] || fail "$environment render is missing"
  json=$(yq eval-all -o=json '[.]' "$manifest")

  printf '%s' "$json" | jq -e '
    [.[].spec.template.spec.containers[]?.image, .[].spec.template.spec.initContainers[]?.image]
    | all(. == null or test("@sha256:[0-9a-f]{64}$"))' >/dev/null || fail "$environment contains a mutable or invalid image reference"
  printf '%s' "$json" | jq -e '
    [.[].spec.template.spec.containers[]?, .[].spec.template.spec.initContainers[]?]
    | all(. == null or (
        .securityContext.allowPrivilegeEscalation == false and
        .securityContext.readOnlyRootFilesystem == true and
        (.securityContext.capabilities.drop | index("ALL")) != null))' >/dev/null || fail "$environment contains an unhardened container"
  printf '%s' "$json" | jq -e '
    [.[].spec.template.spec?]
    | all(. == null or (.automountServiceAccountToken == false and .securityContext.runAsNonRoot == true and .securityContext.seccompProfile.type == "RuntimeDefault"))' >/dev/null || fail "$environment contains an unhardened pod"
  printf '%s' "$json" | jq -e '
    any(.[]; .kind == "Job" and .metadata.name == "router-migrate" and
      .metadata.annotations["argocd.argoproj.io/hook"] == "PreSync" and
      .metadata.annotations["argocd.argoproj.io/hook-delete-policy"] == "BeforeHookCreation,HookSucceeded" and
      .metadata.annotations["argocd.argoproj.io/sync-wave"] == "0" and
      .spec.backoffLimit == 2 and .spec.activeDeadlineSeconds == 300 and
      .spec.template.spec.restartPolicy == "OnFailure" and
      .spec.template.spec.serviceAccountName == "router-migrate" and
      .spec.template.spec.containers[0].args == ["migrate"])' >/dev/null || fail "$environment has no blocking Argo CD migration hook"
  printf '%s' "$json" | jq -e '
    any(.[]; .kind == "ServiceAccount" and .metadata.name == "router-migrate" and
      .metadata.annotations["argocd.argoproj.io/hook"] == "PreSync" and
      .metadata.annotations["argocd.argoproj.io/hook-delete-policy"] == "BeforeHookCreation" and
      .metadata.annotations["argocd.argoproj.io/sync-wave"] == "-1")' >/dev/null || fail "$environment migration hook ServiceAccount is not ordered before the Job"
  printf '%s' "$json" | jq -e '
    any(.[]; .kind == "NetworkPolicy" and .metadata.name == "default-deny-ingress" and .spec.policyTypes == ["Ingress"] and .spec.podSelector == {})' >/dev/null || fail "$environment has no default-deny-ingress NetworkPolicy"
  printf '%s' "$json" | jq -e '
    [.[].spec.policyTypes[]?] | index("Egress") == null' >/dev/null || fail "$environment contains an egress-isolating NetworkPolicy"
  printf '%s' "$json" | jq -e '
    any(.[]; .kind == "NetworkPolicy" and .metadata.name == "router-ingress" and
      any(.spec.ingress[]; has("from") | not) and
      any(.spec.ingress[].ports[]; .protocol == "TCP" and .port == 8080))' >/dev/null || fail "$environment Router ingress depends on a controller namespace"
  printf '%s' "$json" | jq -e '
    any(.[]; .kind == "Deployment" and .metadata.name == "router" and
      .spec.replicas == 1 and .spec.strategy.type == "Recreate")' >/dev/null || fail "$environment Router topology is not deterministic"
  printf '%s' "$json" | jq -e '
    all(.[]; .kind != "Ingress" or
      (((.metadata.annotations // {}) | length) == 0 and (.spec | has("ingressClassName") | not)))' >/dev/null || fail "$environment Ingress selects a controller in the shared manifest"

  if [ "$environment" = e2e ]; then
    printf '%s' "$json" | jq -e --arg namespace "$e2e_namespace" '
      any(.[]; .kind == "Namespace" and .metadata.name == $namespace) and
      all(.[]; .kind == "Namespace" or .metadata.namespace == $namespace)' >/dev/null || fail 'e2e does not use the exact approved namespace'
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "ExternalSecret") | not' >/dev/null || fail 'e2e contains an ExternalSecret'
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "Secret" and .metadata.name == "mcp-router-secrets")' >/dev/null || fail 'e2e has no generated native Secret'
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "Deployment" and .metadata.name == "postgres" and (.spec.template.spec.containers[0].image | startswith("postgres@sha256:")))' >/dev/null || fail 'e2e does not contain digest-pinned PostgreSQL 17'
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "Deployment" and .metadata.name == "keycloak" and (.spec.template.spec.containers[0].image | startswith("quay.io/keycloak/keycloak@sha256:")))' >/dev/null || fail 'e2e does not contain digest-pinned Keycloak 26.3'
    actual_e2e_realm=$(printf '%s' "$json" | jq -er '
      [.[] | select(.kind == "ConfigMap" and .metadata.name == "keycloak-realm") |
        .data["mcp-router-local-realm.json"]][0]') || fail 'e2e has no generated local Keycloak realm ConfigMap'
    [ "$(printf '%s' "$actual_e2e_realm" | jq -S -c .)" = "$expected_e2e_realm" ] || fail 'e2e Keycloak realm was not generated from the canonical local source'
    printf '%s' "$json" | jq -e --arg issuer "$e2e_issuer" '
      any(.[]; .kind == "ConfigMap" and .metadata.name == "mcp-router-config" and
        .data.OIDC_ISSUER == $issuer and .data.ADMIN_OIDC_ISSUER == $issuer)' >/dev/null || fail 'e2e issuer is not the exact in-cluster service.namespace address'
    printf '%s' "$json" | jq -e --arg issuer "$e2e_issuer" '
      any(.[]; .kind == "Job" and .metadata.name == "keycloak-token-probe" and
        any(.spec.template.spec.containers[0].env[]; .name == "OIDC_ISSUER" and .value == $issuer))' >/dev/null || fail 'e2e has no exact-issuer ID-token probe'
    printf '%s' "$json" | jq -e '
      any(.[]; .kind == "ConfigMap" and .metadata.name == "mcp-router-config" and
        .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS == "")' >/dev/null || fail 'e2e trusts an ingress proxy'
  else
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "ExternalSecret" and .apiVersion == "external-secrets.io/v1")' >/dev/null || fail "$environment has no ESO v1 ExternalSecret"
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "Secret" or (.kind == "Deployment" and (.metadata.name == "postgres" or .metadata.name == "keycloak" or .metadata.name == "mock-mcp"))) | not' >/dev/null || fail "$environment contains an in-cluster production dependency"
    printf '%s' "$json" | jq -e 'any(.[]; .kind == "ConfigMap" and .metadata.name == "mcp-router-config" and .data.ALLOW_PRIVATE_UPSTREAMS == "false" and .data.MCP_ROUTER_LOCAL_PROFILE == "false" and .data.ADMIN_COOKIE_SECURE == "true")' >/dev/null || fail "$environment enables a local-only unsafe flag"
    printf '%s' "$json" | jq -e --arg placeholder "$trusted_proxy_placeholder" '
      any(.[]; .kind == "ConfigMap" and .metadata.name == "mcp-router-config" and
        .data.MCP_ROUTER_TRUSTED_PROXY_CIDRS == $placeholder)' >/dev/null || fail "$environment does not require explicit ingress proxy CIDRs"
  fi
done
