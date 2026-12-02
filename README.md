# poc-app

Minimal Go HTTP service used for the GitOps 2.0 POC (`karan-devops-509/gitops-poc`).

## Endpoints
- `GET /` and `GET /health`: returns `200 {"status":"ok"}`
- `GET /info`: reports `APP_ENV`, `APP_VERSION`, and whether `POC_API_SECRET` (from SealedSecret) is loaded via SHA-256 prefix without exposing plaintext.

## CI Trigger Model
- Push to `develop`: calls `karan-devops-509/gitops-poc/.github/workflows/deploy.yml@main` with `target_env: dev` (build, Trivy scan, CycloneDX SBOM + Cosign sign, open PR to `gitops-poc`).
- Manual `workflow_dispatch`: promotes an existing `@sha256` digest to `target_env: prod` (`cosign verify` + fast Trivy scan, no rebuild, open PR to `gitops-poc`).
