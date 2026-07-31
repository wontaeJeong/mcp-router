# Supply Chain

## Release workflow

`.github/workflows/release-images.yml` runs for `v*` tags and publishes into the triggering repository's GHCR namespace, so a fork can execute the same acceptance without writing to the upstream namespace. It builds multi-platform Router and Admin Web images for `linux/amd64` and `linux/arm64`. Every third-party action is pinned to a full commit SHA with a release-version annotation.

Each build first publishes an immutable full-Git-SHA candidate. Its digest must pass a Trivy gate for every `HIGH` and `CRITICAL` finding, including findings without a fix, before the `v*` release tag is assigned. The accepted digest receives a Syft SPDX JSON SBOM and GitHub SLSA build provenance and is signed keylessly with Cosign. CI-only release verification checks the exact repository, `release-images.yml`, tag ref, and GitHub OIDC issuer. No signing or verification credentials enter runtime workloads.

The uploaded release evidence contains the image digest and its SBOM. GitHub artifact attestations and registry signatures remain attached to the published digest. Mock MCP is test-only and is not a release image.

## Validation and promotion

Run `make verify-release-workflow` for source-template, workflow, and signed-promotion validation. A protected tag run is the authority for published scan, SBOM, provenance, signing, and verification records. Promotion uses `scripts/promote-argocd.sh ENVIRONMENT REPOSITORY_URL ROUTER_DIGEST ADMIN_DIGEST RELEASE_TAG`. Before changing a manifest, it verifies both supplied GHCR digests with Cosign against the exact `REPOSITORY_URL` owner/repository, `.github/workflows/release-images.yml`, `RELEASE_TAG`, and `https://token.actions.githubusercontent.com` identity. It then changes overlay digests without rebuilding the images and pins the Application to the P1 Git SHA as described in [`argocd-operations.md`](argocd-operations.md).
