# 공급망

## Release workflow

`.github/workflows/release-images.yml`은 `v*` tag에서 실행되고 trigger한 repository의 GHCR namespace에 publish하므로 fork도 upstream namespace에 쓰지 않고 동일한 acceptance를 실행할 수 있습니다. `linux/amd64`와 `linux/arm64`용 Router 및 Admin Web multi-platform image를 build합니다. 모든 third-party action은 release-version annotation과 함께 full commit SHA로 고정됩니다.

각 build는 먼저 full Git SHA로 고정된 candidate를 publish합니다. 해당 digest가 fix가 없는 finding을 포함한 모든 `HIGH`, `CRITICAL` finding에 대한 Trivy gate를 통과해야 `v*` release tag가 지정됩니다. 승인된 digest는 Syft SPDX JSON SBOM과 GitHub SLSA build provenance를 받고 Cosign keyless signing됩니다. CI-only release verification은 정확한 repository, `release-images.yml`, tag ref, GitHub OIDC issuer를 검증합니다. Signing 또는 verification credential은 runtime workload에 들어가지 않습니다.

Upload된 release evidence는 image digest와 SBOM을 포함합니다. GitHub artifact attestation과 registry signature는 publish된 digest에 연결됩니다. Mock MCP는 test-only이며 release image가 아닙니다.

## Validation과 promotion

Source-template, workflow, signed-promotion validation은 `make verify-release-workflow`로 실행합니다. Protected tag run이 publish된 scan, SBOM, provenance, signing, verification record의 기준입니다. Promotion은 `scripts/promote-argocd.sh ENVIRONMENT REPOSITORY_URL ROUTER_DIGEST ADMIN_DIGEST RELEASE_TAG`를 사용합니다. Manifest를 변경하기 전에 두 GHCR digest를 정확한 `REPOSITORY_URL` owner/repository, `.github/workflows/release-images.yml`, `RELEASE_TAG`, `https://token.actions.githubusercontent.com` identity에 대해 Cosign으로 검증합니다. 이후 image를 다시 build하지 않고 overlay digest를 변경한 다음 [`argocd-operations.md`](argocd-operations.md)에 설명된 대로 Application을 P1 Git SHA에 고정합니다.
