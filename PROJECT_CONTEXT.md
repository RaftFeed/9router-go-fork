# 9Router Go deployment fork

## Locked decisions
- Keep upstream gateway behavior. The fork supplies the VPS deployment workflow.
- Test models through the gateway independently of client defaults. John remains on Hydrogen for chat and video.

## Deployment
- After every upstream sync, verify that `Deploy site` stays disabled on this fork. Run `gh api repos/RaftFeed/9router-go-fork/actions/workflows/pages.yml --jq .state` and expect `disabled_manually`. Check for renamed or replacement Pages workflows and verify those are disabled too. Keep CI and lint enabled.
- Deploy VPS runs for production changes pushed to main or a manual dispatch on main. Pull requests, workflow-only changes, docs and test-only changes covered by paths-ignore do not deploy. Build the web app with Bun, then run go vet ./... and go test ./... with the pinned toolchain before deployment.
- Coolify builds local/9router-go:latest from the VPS checkout. Keep GO_VERSION in both the saved and rendered Compose build arguments aligned with scripts/go-version.sh.
- Preserve the running image as local/9router-go:rollback and back up the persistent SQLite database before upgrades. Check /api/health, /api/version, the running image ID and direct model responses after rollout.

## CI
Push and nightly race checks run chat and all other packages on separate runners. Keep both checks enabled and retain the changed-package scope on pull requests. The per-package timeout is 45 minutes in CI and make test-race.

Nightly runs cover lint, integration and both race checks. Push, PR and manual runs retain build, platform and dashboard checks.

## Recent checkpoints
- 2027-01-01. Replaced fixed deadlines behind 15 Go failures and the plan badge E2E failure. With process-local clocks, 78 Go tests passed on 2028-01-01, 2029-12-31, 2030-01-01, 2099-01-03 and 2100-01-03. The badge suite passed in Chromium at real time and in 2100. Linux `go test -count=1 ./...`, `go vet ./...` and the host build with existing web assets passed. All 1,335 web unit tests passed on rerun after a transient web-build fingerprint failure.
- 2027-01-01. Applied luqman-v1/9router-go#3237 (c6b3f1af2d) after the fixed GLM reset card dates expired in nightly run 53131547032. On Linux with Go 1.27.5, the GLM tests, `go test -count=1 ./...`, `go vet ./...` and the host build with existing web assets passed.
- 2026-12-28. Scoped CI and VPS triggers. Replaced the process-wide allocation proxy for the masked-key fast path with direct gate and decode checks. Allocation tracking is now in BenchmarkRedactStoredSecretsMaskedKey. actionlint and ten focused test repetitions passed on Windows.
- 2026-12-28. Split the race check after chat exceeded 30 minutes in run 52238102275. actionlint and the package selection checks passed locally (1 chat + 98 others, no overlap). PR simulations covered Go and non-Go changes. Reproduced a dashboard test reading the initial thinking mode before settings loaded. Both selector tests passed with normal and delayed API responses after waiting for the saved value.
- 2026-12-28. Synced stable v1.9.21 (c0c9eb46). Production code matches the tag. Web build, Go 1.27.5 vet and full tests passed on Linux with a native PATH. Windows full suite has platform failures. VPS and Windows SQLite backups passed quick_check. Windows stable health and Hydrogen chat passed. Keep private provider experiments outside main.
