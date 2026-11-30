# QA-MISCHIEF-002-R2 — JIT-agent battery evidence (2026-11-30)

Row: QA-MISCHIEF-002-R2 (P1) — TestOwnerSurvivesKill9AndRevertsAtTTL red on JIT agents
(signature: cli reaped, then timeout waiting for pre-fault state restored after CLI kill -9),
green on dev box / hosted CI. Evidence leg only; no product code changed.

## AC1 verdict

**The test PASSED on the JIT agent.** Measured shape, captured pre-destroy:

- `--- PASS: TestOwnerSurvivesKill9AndRevertsAtTTL (6.93s)` + `lifecycle_test.go:643: cli reaped`
  (verbose probe run on the live agent 7d12b291; see probe-reverter-verbose.log).
- The package `internal/reverter` is green in ALL FOUR suite-bearing battery cells on the agent:
  `tests` ok 16.316s, `ci-pass` (act) ok 13.718s, `chaos-resource` (3G cap) ok 16.661s,
  `chaos-disconnect` (GOPROXY=off) ok 16.376s.
- Detach mode recorded by the CLI for the reverter owner = `systemd-run` (not the setsid fallback):
  `{"type":"hold_expired",...,"fields":{"expiry_unix":"1796029389","mode":"systemd-run"}}`
- The owner is a real separate process and survived the CLI SIGKILL:
  arm_pid (CLI) = 935661, `revert_proof` own_pid = 935668, outcome=reverted, reason=ttl_expiry,
  role=owner, detail "check: same".
- Unit state (post-run, transient unit): `ActiveState=inactive`, `SubState=dead`,
  `ExecMainStatus=0`, `ExecMainCode=0`; journal shows the unit Started via `[systemd-run]`
  `/tmp/go-build.../reverter.test __owner ... -hold ef643448085d7547 -expiry ...`.

So on this JIT agent class (bunker-drs-01) at 6559c38 the row's red mechanism does NOT reproduce:
the user systemd manager is reachable, detach takes the `systemd-run` path, and the detached owner
reverts the file at TTL after the CLI is SIGKILLed. If the red ever reproduces, the discriminating
probes are: hold_expired `mode=` (systemd-run vs setsid fallback) and the unit's
ActiveState/ExecMainStatus in this exact window.

## Run provenance

- Server: **bunker-drs-01** (chosen: empty roster, `/` 1% used, /tmp 3% used, 8 cores, load 0.01;
  it also hosted the 2026-11-29 mischief battery that graded ci-pass OK).
  Attempt 1 on bunker-las-03 was refused at spawn: `spawn 463a142d failed at stage keygen:
  ssh-keygen failed: exit status 255 (Unable to save public key to /tmp/bunker-key-463a142d.pub:
  No space left on device)` — archived as `attempt1-bunker-las-03-spawn-failed.jsonl`.
  One retry only, per brief.
- Agent id: **7d12b291** (kept alive with `--keep` until probes were on disk; destroyed after
  harvest/collect — teardown verified separately).
- Tested tree: **6559c385a1dc3974917ada9fd58aee8c6c75ff46** (battery head). TARGET-BINDING
  verdict=bound (target=mischief runner=mischief repo-identity=mischief, origin-remote
  git@github.com:trouble-agent/mischief.git, head=6559c385a1dc…). Agent-side tree sha
  `33105610c49944d86208ff3e3c4d3b091df0b78f` == controller tree sha for 6559c38; tracked-file
  count 489 == 489.
- Launch: the worker worktree is a linked git worktree (`.git` is a file), which the launcher
  treats as a plain directory and silently rejects; the battery ran from a scratch clone of the
  worktree pinned at 6559c38 (`/home/kara/.hermes/cache/scratch/mischief-20261130-0746/src`,
  origin URL set to the real remote so repo identity resolved to `mischief`).
- Launch rc=0 at 08:48:59Z (`LAUNCHED agent=7d12b291 evidence=…/qa-evidence-qa-mischief-002-r2.jsonl`),
  agent-side `qa-run.finished` at 08:56Z, collect at 09:04:59Z
  (`COLLECTED agent=7d12b291 rows=23`, EVIDENCE-ROWS=27, EVIDENCE-SHA256=a511da3e…).
- Env: `BUNKER_QA_TTL=8h`, `BUNKER_QA_ORPHAN_TTL=6h`, `BUNKER_QA_TICK_PID` = long-lived wrapper
  PID (held through launch + probes + collect), `CODING_HERMES_PROJECT/TARGET=mischief`.
  Full log: `launch-log.txt` in the durable evidence home.

## Cell outcomes (20 distinct cells, 23 agent rows + 4 collect-bookkeeping rows = 27 rows)

| cell | status | note |
|---|---|---|
| target-binding | OK | target=mischief runner=mischief repo=mischief identity_source=origin-remote head=6559c385a1dc |
| fresh-install | OK | make bin + scripts/install-check.sh, artifact mischief |
| toolchain-bootstrap | OK ×9 | harness provisioning rows (Go/Node/jq/zig etc.) |
| lint | OK | |
| tests | FAIL | internal/reverter OK 16.316s; FAILs only cmd/mischief (TestProfileErrnoCLI jsonschema, TestProfileRunJSONIsTheOnlyStdoutByte/TextMode) — known QA-MISCHIEF-010 mechanism |
| ci-pass | OK | act 1 job green; internal/reverter ok 13.718s inside the CI job |
| upgrade | FAIL | v0.1.0 tree has no `scripts/install-check.sh` (rc=127) — wrapper-pinned install cmd vs v0.1.0 tree, harness premise, not product |
| chaos-resource | FAIL | same three cmd/mischief profile tests under the 3G cap; internal/reverter ok 16.661s; no kill/OOM signature |
| chaos-disconnect | OK | internal/reverter ok 16.376s (GOPROXY=off) |
| chaos-errorpath | OK | clean error rc=2 on missing config |
| chaos-corruption | N/A | no db/state files |
| chaos-shutdown | SKIPPED | controller-is-live-Hermes safety gate |
| docker-deploy | SKIPPED | controller-is-live-Hermes safety gate |
| docker_build | N/A | no Dockerfile trigger |
| compose_config | N/A | no compose file trigger |
| ui-probe | INFO | go-native start not a long-running server (owner QA-MISCHIEF-008) |
| collect / evidence-outside-repo | OK / WARN | collection bookkeeping rows |

## Durable evidence (all under /home/kara/.hermes/qa/evidence/mischief/qa-mischief-002-r2-20261130/)

| file | sha256 |
|---|---|
| evidence.jsonl (27 rows; == collect EVIDENCE-SHA256) | a511da3e3102d5d952f980e9d5e0e384ddde9efe239633a0f780ce547a4b0aa0 |
| evidence-collected-copy.jsonl (from EVIDENCE-DIR; byte-identical) | a511da3e3102d5d952f980e9d5e0e384ddde9efe239633a0f780ce547a4b0aa0 |
| probes/probe-journal-owner-units.txt | 44354102698ab88eacfd5b426626a5f190e52360b2c322a1271fae8f9160e7c1 |
| probes/probe-unit-states.txt | 9db905db1f5dff7399522a8331b8ee585bda441f498c9d26273dc54b96ffdb37 |
| probes/probe-reverter-verbose.log | a48d5422e027890f1469b986d1ff0e28e72b676a2113db1685a53be60fdf72ba |
| probes/probe-reverter-journal.jsonl | 762ad7ebf835aaeb3cc82c86c10f63c3970368ecc6c2f019fe1ef9a4ffadac12 |
| probes/probe-detach-mode.txt | bf1842167661d17c471aa3c9c1190637319437105a500138d123a0abeabdbf47 |

Probe meanings:
- probe-journal-owner-units.txt — `journalctl --user -u 'mischief-owner-*'` for the battery tests
  window (03:50:42-03:50:55 local): 4 transient units Started via [systemd-run]; survivor unit
  22a21bd28ec37925 has no stop line (owner outlived the CLI), the other three Stopped cleanly.
- probe-unit-states.txt — `systemctl --user show` for the probe-run unit: ActiveState=inactive,
  SubState=dead, ExecMainStatus=0, ExecMainCode=0; unit journal lines; `list-units` empty
  (transient units GC'd) after the runs.
- probe-reverter-verbose.log — `go test ./internal/reverter -count=1 -run
  TestOwnerSurvivesKill9AndRevertsAtTTL -v` on the live agent: PASS 6.93s, "cli reaped".
- probe-reverter-journal.jsonl — the test's own reverter.jsonl (arm / land / hold_expired /
  revert_proof), captured from the tempdir before t.Cleanup removed it.
- probe-detach-mode.txt — exact detach-decision lines + interpretation.

Collect persist dir: `/home/kara/.hermes/qa/evidence/mischief/qa-20261130T090459Z/`
(evidence.jsonl, logs/qa-logs-893932/, manifest.json — copied here as `logs-qa-logs-893932/`
and `collect-manifest.json`).

## AC2 — dev-box gate arm (worktree, ambient GOTMPDIR unset)

Ambient value observed: `GOTMPDIR=/mnt/ssd/caches/hermes-go-tmp`.

```
env -u GOTMPDIR go test ./internal/reverter -count=1 -run TestOwnerSurvivesKill9AndRevertsAtTTL
→ ok github.com/trouble-agent/mischief/internal/reverter 6.389s   rc=0

env -u GOTMPDIR go test ./internal/reverter -count=1
→ ok github.com/trouble-agent/mischief/internal/reverter 24.562s  rc=0
```

The full `go test ./...` suite was NOT run on this host (single-owner; the foreman runs it at merge).

## Notes for the board

- AC1 satisfied by the measured PASS + detach/unit shape above. The red signature did not
  reproduce on bunker-drs-01 at 6559c38; the probes name the discriminating fields for any
  future red (detach mode, unit ActiveState/ExecMainStatus, owner pid vs CLI pid).
- The three non-reverter FAILs are pre-existing/known: cmd/mischief profile tests (QA-MISCHIEF-010)
  and the upgrade cell's v0.1.0-tree missing install-check.sh (harness premise).
- Battery ran entirely on the JIT agent; agent 7d12b291 was destroyed only after evidence,
  per-cell logs and probes were on the controller and verified.
