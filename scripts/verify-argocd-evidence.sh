#!/usr/bin/env sh

root=${root:?}
work=${work:?}
phase=${phase:?}
p1_sha=${p1_sha:-}
p2_sha=${p2_sha:-}
failure_sha=${failure_sha:-}
failure_operation_phase=${failure_operation_phase:-}
failure_hook_phase=${failure_hook_phase:-}

dump_failure_state() {
  timestamp=$(date -u '+%Y%m%dT%H%M%SZ')
  dump="$root/.omo/evidence/task-12-argocd-failure-$timestamp"
  mkdir -p "$dump"
  head=$(git -C "$root" rev-parse HEAD)
  jq -n --arg phase "$phase" --arg head "$head" \
    '{task:12,status:"FAIL",phase:$phase,sourceHead:$head}' >"$dump/summary.json"
  if [ -n "$context" ]; then
    if kubectl --context "$context" get pods,jobs -A -o json >"$work/failure-resources.json" 2>/dev/null; then
      jq '{items:[.items[] | {
        apiVersion,kind,
        metadata:{namespace:.metadata.namespace,name:.metadata.name},
        status:{phase:.status.phase,conditions:.status.conditions,
          containerStatuses:[.status.containerStatuses[]? | {name,ready,restartCount,state}]}
      }]}' "$work/failure-resources.json" >"$dump/resources.json"
    fi
    if kubectl --context "$context" -n argocd get application mcp-router-e2e \
      -o json >"$work/failure-application.json" 2>/dev/null; then
      jq '{
        metadata:{name:.metadata.name},
        spec:{source:{repoURL:.spec.source.repoURL,path:.spec.source.path,targetRevision:.spec.source.targetRevision}},
        status:{sync:.status.sync,health:.status.health,operationState:{phase:.status.operationState.phase,
          message:.status.operationState.message,syncResult:{revision:.status.operationState.syncResult.revision,
            resources:.status.operationState.syncResult.resources}}}
      }' "$work/failure-application.json" >"$dump/application.json"
    fi
  fi
  for artifact in "$dump"/*.json; do
    if [ -s "$artifact" ] && ! "$root/scripts/verify-ci-evidence.sh" "$artifact"; then
      rm -rf "$dump"
      printf 'Rejected unsafe failure dump: %s\n' "$dump" >&2
      return 1
    fi
  done
  printf 'Sanitized failure dump: %s\n' "$dump" >&2
}

source_sha256() {
  openssl dgst -sha256 -r "$1" | cut -d ' ' -f 1
}

finalize_evidence() {
  evidence="$root/.omo/evidence/task-12-complete-prd-delivery.json"
  mkdir -p "$(dirname "$evidence")"
  head=$(git -C "$root" rev-parse HEAD)
  verifier_sha=$(source_sha256 "$root/scripts/verify-argocd.sh")
  library_sha=$(source_sha256 "$root/scripts/verify-argocd-lib.sh")
  cluster_sha=$(source_sha256 "$root/scripts/verify-argocd-cluster.sh")
  acceptance_sha=$(source_sha256 "$root/scripts/verify-argocd-acceptance.sh")
  evidence_sha=$(source_sha256 "$root/scripts/verify-argocd-evidence.sh")
  signals_sha=$(source_sha256 "$root/scripts/verification-signals.sh")
  workflow_sha=$(source_sha256 "$root/.github/workflows/release-images.yml")
  workloads_sha=$(source_sha256 "$root/deploy/kustomize/base/workloads.yaml")
  jq -n \
    --arg head "$head" --arg verifier "$verifier_sha" --arg library "$library_sha" \
    --arg cluster "$cluster_sha" --arg acceptance "$acceptance_sha" --arg evidence "$evidence_sha" \
    --arg signals "$signals_sha" --arg workflow "$workflow_sha" --arg workloads "$workloads_sha" \
    --arg p1 "$p1_sha" --arg p2 "$p2_sha" --arg failedRevision "$failure_sha" \
    --arg failureOperationPhase "$failure_operation_phase" --arg failureHookPhase "$failure_hook_phase" \
    '{task:12,status:"PASS",runtime:{kind:"v0.30.0",kubernetes:"v1.34.0",argocd:"v3.1.8"},
      source:{head:$head,verifyArgocdSha256:$verifier,verifyArgocdLibrarySha256:$library,
        verifyArgocdClusterSha256:$cluster,verifyArgocdAcceptanceSha256:$acceptance,
        verifyArgocdEvidenceSha256:$evidence,verificationSignalsSha256:$signals,
        releaseWorkflowSha256:$workflow,workloadsSha256:$workloads},
      promotion:{p1:$p1,p2:$p2,failedRevision:$failedRevision},
      checks:{registryDigestPulls:true,pinnedArgoInstall:true,platformReady:true,tokenProbe:true,
        preSyncMigration:{operationPhase:"Succeeded",hookPhase:"Succeeded"},selfHeal:true,
        migrationFailure:{operationPhase:$failureOperationPhase,hookPhase:$failureHookPhase,rolloutBlocked:true},
        rollback:true,cleanup:{kindClusterDeleted:true,registryDeleted:true,temporaryWorkRemoved:true}}}' \
    >"$evidence"
  "$root/scripts/verify-ci-evidence.sh" "$evidence"
  printf 'Sanitized acceptance evidence: %s\n' "$evidence"
}
