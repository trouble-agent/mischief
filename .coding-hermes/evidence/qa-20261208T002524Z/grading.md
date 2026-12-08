# Mischief QA grading — mischief-qa-2026-12-08-00-02-51

Tested source: 8cba77acbb915e36684b703e3b7139340291311a
Tested tree: f2eda7ee3697a1204a149c76919226e72c69bc19 (agent clean-status receipt empty)
Agent: 5b6bc415 @ bunker-mvp; private /tmp; 4 CPU; Go 1.27.4 discovered for go.mod floor 1.24
Agent evidence: 24 rows, 16 distinct tokens, sha256 353d0a541ee817399ef63d87822e6b5e30b57ddaf59c54ae161f8f8d445e2077
Collector evidence: 28 rows, sha256 6aac87a1f93110ba663bcce38a83a1a3f8b8239dd6dfe9b539c20930add0b091
Completion marker: harvested; pre-collect exec rc=0; post-collect all-status list absent and exec not_found.

Interpretive cell map (raw logs override emitter headlines):

| cell | grade | basis |
|---|---|---|
| toolchain-bootstrap | OK | Go/gcc/make/jq/compose/buildx/node installed; harness compose and node checks passed. |
| fresh-install | OK | go build ./... completed; inst.log records dependency download. |
| lint | OK | go vet ./... rc=0. |
| tests | FAIL | Full unrestricted go test ./... -count=1: internal/reverter TestOwnerSurvivesKill9AndRevertsAtTTL failed at lifecycle_test.go:643,648. Owner QA-MISCHIEF-002-R3. |
| docker_build | N/A | No Dockerfile trigger. |
| compose_config | N/A | No compose file trigger. |
| ci-pass | FAIL | act Build & Test reached Registry drift gate, then tools/check_registry_drift.py failed with ModuleNotFoundError: No module named 'yaml'; workflow invokes the script without provisioning PyYAML. Owner QA-MISCHIEF-012. Native replay in the same cell also failed the TTL test. Hosted CI at the exact SHA is green, so this is clean-act portability debt, not a hosted-CI regression. |
| upgrade | OK | v0.1.0 tree and HEAD both built/reinstalled; persistent-state migration not claimed. |
| docker-deploy | N/A | No compose file. |
| ui-probe | INFO / HTTP UNVERIFIED | Raw FAIL is the known bare-go-run usage exit 2; no serve process or HTTP probe ran. Existing owner QA-MISCHIEF-008. |
| chaos-disconnect | FAIL | Raw emitter says OK, but disc.log ends in the same full-suite TTL test failure; network-cut marker exists, suite result is red. Same owner QA-MISCHIEF-002-R3. |
| chaos-shutdown | N/A | No compose file. |
| chaos-corruption | INFO / behavior UNVERIFIED | Torn and malformed board controls only produced the bare usage banner; no corruption-loading path was exercised. Harness probe gap, not a product defect. |
| chaos-resource | FAIL | Full suite under effective 3145728 KB cap failed only internal/reverter TestOwnerSurvivesKill9AndRevertsAtTTL; no OOM signature. Same owner QA-MISCHIEF-002-R3. |
| chaos-errorpath | UNVERIFIED | Raw emitter says OK, but ep.log is only the bare usage banner; no missing config was supplied. Existing owner QA-MISCHIEF-008. |

Supplemental diagnostics on the same agent after the full battery: go test ./internal/reverter -count=1 passed (20.523s), then -count=3 passed (62.729s). The full-suite failure is therefore intermittent/order-or-load sensitive, not deterministic in isolation. This does not erase the three full-suite reds; it narrows the recurrence and is recorded in QA-MISCHIEF-002-R3.

Cycle 1 launch attempt on bunker-las-02 was refused before spawn because /tmp had 7,709,400 KiB free against an 8 GiB floor. No product cell ran in that attempt.
