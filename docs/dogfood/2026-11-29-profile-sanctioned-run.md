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

finding.json carries three notes worth an operator's attention: the scratch
target grades mischief's own reference writer (not an external program); the
scope ladder and AC-19 selftest rail are not enforced by `profile run`; the AC-8
load gate is not wired into `profile run` in this build. These are disclosed by
the product at runtime, and load-gate work is already tracked on the board —
noted here, not re-filed.

## Verdict impact

Delivery 1's rough edge ("sanctioned profile execution remains unverified") is
RESOLVED: the promise chain — discover profiles, build, list, sanctioned run,
truthful finding and correct exit codes in both directions — now holds live.
The README front-door gap (MISCHIEF-DF-078) remains the open finding.

Evidence: `.coding-hermes/evidence/mischief-dogfood-2026-11-29-05-53-32-d2/`.
