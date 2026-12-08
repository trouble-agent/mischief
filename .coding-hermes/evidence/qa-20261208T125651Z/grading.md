# Mischief QA — 2026-12-08-12-36-20

Binding: project=mischief, lane=mischief-qa, tested_sha=f002022179cb9fba99ff06b0a543f3595695cfb6, tested_tree=0da8cd18fdb97bb8d23ea0cdf37f3a85c387cdfc, agent=4fbe9663, server=bunker-drs-01. Agent-owned evidence was harvested before collect; tree matched and porcelain was empty. Agent-owned evidence sha256=0c2d37264707cf4e5937656f5f9e317c43635a7bca04e370fe5a4413f1d25d16 (23 rows). Collected wrapper evidence sha256=ded5e332f10603b21dbba796ca1d580142e1f3c43b147f7a37cf3c7a6fb9065e (27 rows). Teardown: agent absent from all-status census and registry exec returns not_found.

Effective cell grading (raw verdict retained in evidence.jsonl):

- fresh-install: OK. `go build ./...` passed. Repository-declared install contract supplemented on the same clean agent: `make bin` rc=0 and `./scripts/install-check.sh` rc=0.
- lint: OK. `go vet ./...` rc=0.
- tests: OK. Unrestricted `go test ./... -count=1` rc=0, 24/24 packages; internal/reverter 17.580s. This is fresh evidence for QA-MISCHIEF-002-R4, not a closure (its AC asks three consecutive unrestricted runs).
- docker_build: N/A. No Dockerfile trigger.
- compose_config: N/A. No Compose trigger.
- ci-pass: OK. Full act replay, one job succeeded; Build, Vet, Tests, shim build/live proof, drift gates, PyYAML install, registry gate, verdict export gate/tests all ran.
- upgrade: OK after supplement. Raw up1.log/up2.log were zero-byte, so the raw OK alone was not accepted. Same-agent supplement rebuilt the exact local `git archive v0.1.0` tree (rc=0) and HEAD (rc=0), with explicit receipt.
- docker-deploy: SKIPPED. Controller-live-host safety gate; no Compose product surface.
- ui-probe: raw FAIL retained; effective OK after same-agent supplement using the repository-declared contract (`MISCHIEF_QA_SERVE=1`, isolated run dir, declared metrics port). `GET /metrics` returned HTTP 200 and health.json was present. Raw FAIL is dispatch/contract invocation drift, owned by QA-MISCHIEF-008.
- chaos-disconnect: INFO. Network cut applied; unrestricted suite still passed 24/24. No network dependency observed.
- chaos-shutdown: SKIPPED. Controller-live-host safety gate; no Compose product surface.
- chaos-corruption: UNVERIFIED. The harness selected `.coding-hermes/board/tasks.jsonl`, then started bare `go run ./cmd/mischief` with no subcommand. Both damaged-control logs contain only the usage banner and exit 2; no corruption handling was exercised. Harness/probe-selection defect, not a product result.
- chaos-resource: PASS. Unrestricted suite passed 24/24 under effective 3 GiB cap; internal/reverter 15.882s.
- chaos-errorpath: UNVERIFIED. Raw OK claims a clean missing-config error, but ep.log contains only the same bare-CLI usage banner and exit 2. No missing-config path was exercised.
- collect: OK. 23 agent rows collected; wrapper rows added separately.
- evidence-outside-repo: WARN. Durable copy materialized in this directory.

Supplement receipt: qa-supplement-receipt.log. Supplement logs: qa-supplement-install.log, qa-supplement-up1.log, qa-supplement-up2.log, qa-supplement-ui.log, qa-supplement-metrics.txt.

Committed-copy exclusion: the two generated `corr-{torn,mal}/app` binaries were omitted from Git; the complete raw harvest remains at /home/kara/.hermes/qa/mischief-qa-2026-12-08-12-36-20-harvest. Damaged board fixtures and all text logs are retained.
