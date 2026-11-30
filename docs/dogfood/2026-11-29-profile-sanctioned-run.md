# Sanctioned profile run — completed live (delivery 2, 2026-11-29)

Delivery 1's report (2026-11-29-profile-real-use.md) left one leg UNVERIFIED: a
sanctioned `profile run`. It was not skippable caution — the repo's own isolation
contract (`docs/chaos/MSF-022/chaos-lane-prompt.txt`) forbids a sanction marker on
the scheduler host, so the only honest place for the arm is an ephemeral bunker
agent. This note records that arm, run live this delivery.

## The recipe that works (operator-facing)

1. Spawn an ephemeral agent with a C compiler (the base image carries
   `/usr/bin/cc`; no toolchain provisioning was needed):
   `bunker spawn --server bunker-mvp --ttl 1h`
2. Transport the artifact and both catalogs:
   `bunker cp bin/mischief <agent>:/home/bunker-<id>/mischief`
   `bunker deploy catalog/profiles <agent>:/home/bunker-<id>/catalog/profiles`
   `bunker deploy catalog/faults <agent>:/home/bunker-<id>/catalog/faults`
3. On the AGENT only, provision the reason-bearing marker:
   `printf '<reason line>\n' > $HOME/mischief-sanction`
4. Run the documented worked example (catalog/profiles/README.md) with both halves
   of the sanction:
   `MISCHIEF_SANCTION=1 MISCHIEF_SANCTION_FILE=$HOME/mischief-sanction mischief \
    profile run storage/short-write --target scratch:/tmp/mischief-profile-target \
    --json --seed 7 --profiles-dir catalog/profiles --catalog-dir catalog/faults`
5. Harvest (`bunker pull --recursive`), then `bunker destroy` and verify the agent
   is gone (`bunker list`, `bunker info` → not_found).

## What happened (commit 6417d15, agent 4e8b04d4)

- Unsanctioned control (marker absent + env stripped): refused rc=2 in 5 ms —
  `host_not_sanctioned` naming the agent host, "nothing was written". The gate is
  environment-driven, not host-hardcoded: it holds on a fresh machine with no
  marker, not just on the dev host.
- Sanctioned: rc=0 in 182 ms, finding verdict `passed` (run `934afeaddf554a05`).
  All three `requires` resolved met (cc, scratch-target, writable-target). The
  S-004 shim landed exactly one short write (asked 32, got 16); the reference
  writer looped and landed 32/32 bytes in 2 write(2) calls; the detach control
  re-run applied all bytes with no rule surviving the child. Journal: 9 events,
  terminal `run_closed` with outcome passed.
- Second sanctioned sample: rc=0 in 162 ms — stable, and cheap enough that the
  per-run shim compile does not register as user-noticeable latency for a
  fault-injection harness. No PERF row.

## What the run itself discloses (in-band, honest)

finding.json carried three notes at the time of this run: the scratch target
grades mischief's own reference writer (not an external program); the scope
ladder and AC-19 selftest rail are not enforced by `profile run`; and a stale
note claiming the AC-8 load gate was absent. The first two are accurate
disclosures of this build's limits. The third was wrong: it came from an
unconditional hardcoded string in `internal/profile/executor.go`'s `runNotes()`,
not from the product's runtime behaviour.

**Correction (2026-11-30, MISCHIEF-DF-079):** the AC-8 load gate IS wired into
`profile run` — `cmd/mischief/profile.go` calls `profileLoadGateCheck` at the
doctor's thresholds (`LoadThreshold` 12.0 / `PSIThreshold` 50.0) before any run
dir is created or fault landed, pinned by
`cmd/mischief/profile_load_gate_test.go` (landed by MISCHIEF-RV-005). A
saturated host is refused with the rails' `load_gate` refusal and exit 2,
nothing written; a healthy host proceeds past the gate. The stale note is now
removed from `runNotes()`, and the emitted notes list is pinned by
`internal/profile/executor_test.go`'s
`TestRunNotesNeverClaimTheLoadGateIsMissing`. The 2026-11-29 `finding.json`
sample under the evidence directory remains what that run actually emitted;
this correction records that the shipped gate was present at the same time.

## Verdict impact

Delivery 1's rough edge ("sanctioned profile execution remains unverified") is
RESOLVED: the promise chain — discover profiles, build, list, sanctioned run,
truthful finding and correct exit codes in both directions — now holds live.
The README front-door gap (MISCHIEF-DF-078) remains the open finding.

Evidence: `.coding-hermes/evidence/mischief-dogfood-2026-11-29-05-53-32-d2/`.
