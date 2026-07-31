#!/usr/bin/env sh

work=${work:?}
bare=${bare:?}
tools=${tools:?}
cluster=${cluster:?}
registry=${registry:?}
git_digest=${git_digest:-}

create_cluster() {
  cat >"$work/kind.yaml" <<EOF
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
containerdConfigPatches:
  - |-
    [plugins."io.containerd.grpc.v1.cri".registry.mirrors."localhost:5001"]
      endpoint = ["http://kind-registry:5000"]
nodes:
  - role: control-plane
    image: kindest/node:v1.34.0@sha256:7416a61b42b1662ca6ca89f02028ac133a309a2a30ba309614e8ec94d976dc5a
    extraMounts:
      - hostPath: $bare
        containerPath: /var/lib/mcp-router-git
        readOnly: true
EOF
  "$tools/kind" create cluster --name "$cluster" --config "$work/kind.yaml" --wait 180s
  context="kind-$cluster"
  docker network connect --alias kind-registry kind "$registry"
  node="${cluster}-control-plane"
  docker exec "$node" mkdir -p '/etc/containerd/certs.d/localhost:5001'
  docker exec -i "$node" sh -c "cat >'/etc/containerd/certs.d/localhost:5001/hosts.toml'" <<'EOF'
server = "http://localhost:5001"

[host."http://kind-registry:5000"]
  capabilities = ["pull", "resolve"]
EOF
  kubectl --context "$context" apply -f - >/dev/null <<EOF
apiVersion: v1
kind: ConfigMap
metadata:
  name: local-registry-hosting
  namespace: kube-public
data:
  localRegistryHosting.v1: |
    host: "localhost:5001"
    help: "https://kind.sigs.k8s.io/docs/user/local-registry/"
EOF
}

install_git_daemon() {
  kubectl --context "$context" create namespace argocd >/dev/null
  kubectl --context "$context" apply -f - >/dev/null <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mcp-router-git
  namespace: argocd
spec:
  replicas: 1
  selector:
    matchLabels: {app: mcp-router-git}
  template:
    metadata:
      labels: {app: mcp-router-git}
    spec:
      containers:
        - name: git-daemon
          image: localhost:5001/mcp-router/git-daemon@$git_digest
          ports: [{name: git, containerPort: 9418}]
          volumeMounts: [{name: repository, mountPath: /git, readOnly: true}]
      volumes:
        - name: repository
          hostPath: {path: /var/lib/mcp-router-git, type: Directory}
---
apiVersion: v1
kind: Service
metadata:
  name: mcp-router-git
  namespace: argocd
spec:
  selector: {app: mcp-router-git}
  ports: [{name: git, port: 9418, targetPort: git}]
EOF
  kubectl --context "$context" -n argocd rollout status deployment/mcp-router-git --timeout=180s >/dev/null
}

install_argocd() {
  manifest="$work/argocd-install.yaml"
  curl --fail --silent --show-error --location \
    --connect-timeout 15 --max-time 180 --retry 2 --retry-all-errors \
    https://raw.githubusercontent.com/argoproj/argo-cd/becb020064fe9be5381bf6e5818ff8587ca8f377/manifests/install.yaml \
    --output "$manifest"
  manifest_sha=$(openssl dgst -sha256 -r "$manifest" | cut -d ' ' -f 1)
  [ "$manifest_sha" = ef7e0bc4219861f5e7028d10cf0e4be58cbe3c0a178aa9069eed5c5a0574eb98 ] \
    || fail 'Argo CD v3.1.8 install manifest checksum mismatch'
  kubectl --context "$context" apply --server-side --field-manager=mcp-router-acceptance \
    -n argocd -f "$manifest" >/dev/null
  for crd in applications.argoproj.io applicationsets.argoproj.io appprojects.argoproj.io; do
    kubectl --context "$context" wait --for=condition=Established --timeout=180s "crd/$crd" >/dev/null
  done
  kubectl --context "$context" -n argocd scale deployment \
    argocd-applicationset-controller argocd-dex-server argocd-notifications-controller \
    --replicas=0 >/dev/null
  kubectl --context "$context" -n argocd rollout status deployment/argocd-redis --timeout=300s >/dev/null
  kubectl --context "$context" -n argocd rollout status deployment/argocd-server --timeout=300s >/dev/null
  kubectl --context "$context" -n argocd rollout status deployment/argocd-repo-server --timeout=300s >/dev/null
  kubectl --context "$context" -n argocd rollout status \
    statefulset/argocd-application-controller --timeout=300s >/dev/null
}
