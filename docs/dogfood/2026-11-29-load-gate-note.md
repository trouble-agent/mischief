# The profile finding's load-gate note is false at HEAD — and it already propagated into the record

Dogfood delivery 9 (`mischief-dogfood-2026-11-29-05-53-32`, 2026-11-29).
Target: `/home/kara/mischief`, HEAD `0acf787a55469ab1ea8d96f2242f40fb6577af2c`,
`./bin/mischief` stamped `6417d15ab017`. Row filed: `MISCHIEF-DF-079` (P2).

## The promise this broke

README's headline claim is that verdicts and refusals are honest: *"Revert is
measured, not asserted"*, *"Verdicts are closed and honest"*. A finding
document is the product's primary trust surface — an operator reads
`notes[]` to learn what the run could NOT prove. A note that understates the
product's own safety rails is the same class of defect as a green test that
proves nothing.

## The A/B, one session, one binary

Both directions below ran against the same `bin/mischief` (stamp
`6417d15ab017`) inside this tick, minutes apart.

1. **The AC-8 load gate is wired and refuses.** Four attempts of

   ```
   MISCHIEF_SANCTION=1 MISCHIEF_SANCTION_FILE=<marker> bin/mischief profile run \
     storage/short-write --target scratch:<path> --dir <runs> \
     --catalog-dir catalog/faults --profiles-dir catalog/profiles --json
   ```

   printed

   ```
   profile run: rails: load_gate: host saturated, fault refused — measured loadavg 1m 12.02 >= gate 12.00
   ```

   rc=2, real 0.00–0.02 s, no step applied. Refusals observed at loadavg 1m
   12.02, 12.35, 12.06 (gate 12.00).

2. **The finding still says that gate does not exist.** The one run that got
   past the gate (loadavg 11.95) graded `inconclusive` and emitted a finding
   whose `notes[2]` is:

   ```
   "the AC-8 load gate is not wired into profile run in this build"
   ```

## Why it is structurally wrong, not a race

- The string is hardcoded and unconditional: `internal/profile/executor.go:490`,
  inside `runNotes()`, which `executor.go:324` attaches to **every** finding —
  passed, failed or inconclusive.
- The gate is wired at `cmd/mischief/profile.go:46-63`
  (`profileLoadGateCheck`, thresholds `doctor.LoadThreshold` 12.0 /
  `PSIThreshold` 50.0) and has its own test,
  `cmd/mischief/profile_load_gate_test.go`.
- `MISCHIEF-RV-005` (complete, P1) is the row that applied the gate
  (`80d37f2`), and `76b61fd` updated the PRD (`docs/prd/mischief-v0.1.md:188`).
  The note predates that work (`bf55df1`, PROF-003) and was never revisited.
- No test pins the note text: `grep -rn 'not wired into profile run' --include=*.go .`
  hits only `executor.go:490`, so the staleness was invisible to CI.

## Blast radius — the false claim is already in the repo's record

`docs/dogfood/2026-11-29-profile-sanctioned-run.md:46-51` (delivery 2) quotes
the note as a *product disclosure* and concludes "load-gate work is already
tracked on the board". The record therefore tells the next reader that a
missing rail is a known product limitation, when the rail is present. Any
later dogfood run that trusts it will mis-attribute a load-gate refusal to
something else, or conclude the harness is less safe than it is.

## Fix direction (for the foreman, not this lane)

1. Replace the note with the truth: the gate applies, at the doctor's
   thresholds, before any step is applied — or drop the claim entirely.
2. Pin the emitted note text in a test so a future rail change cannot leave it
   stale (the same failure mode as `MISCHIEF-DF-28`'s "load gate on every
   landing path" help-text claim).
3. Correct `docs/dogfood/2026-11-29-profile-sanctioned-run.md:46-51`.

## Perf evidence gathered this tick (Step 2b)

The headline op **did** run later in the tick, once the ambient load dipped below
the gate (loadavg 1m 10.03, gate 12.00). 10/10 runs passed:

| arm | runs (real, `/usr/bin/time`) | mean |
|---|---|---|
| warm | 0.130, 0.130, 0.120, 0.120, 0.110 s | 122 ms |
| cold (`FADV_DONTNEED` before each run) | 0.140, 0.120, 0.140, 0.140, 0.150 s | 138 ms |

So the headline costs ~120 ms warm and ~140 ms cold; the ~18 ms cold delta is
the 12.7 MB binary faulting in, and the bulk of the wall time is the per-run
shim compile inside the step (`duration_ms: 123` on the passing step). Before
the dip, the same command was refused 12/12 times in 0.00–0.02 s by the AC-8
gate at loadavg 12.02–13.60 — the rail working, not a defect.

All ten passing findings emitted the same false note, so the defect is
unconditional rather than bound to the inconclusive path.

Non-landing verbs, measured on the same binary:

| verb | warm (hyperfine, 20 runs) | cold (`FADV_DONTNEED` per run, 10 runs) | delta |
|---|---|---|---|
| `version` | 4.2 ms ± 0.8 | 17.6 ms ± 1.3 | +13.4 ms |
| `profile list` | 4.5 ms ± 0.8 | 16.8 ms ± 0.6 | +12.3 ms |
| `doctor --json` | 7.1 ms ± 0.8 | 19.5 ms ± 0.8 | +12.4 ms |

**The cold arm is measurable after all.** Earlier deliveries recorded it as
"unmeasurable honestly (clearing shared host caches is forbidden)". It is
measurable without touching the host: `posix_fadvise(POSIX_FADV_DONTNEED)` on
*our own* files drops their clean page-cache pages and nothing else. Proof the
arm was actually cold, via `mincore`:

```
bin/mischief: pages=3101 resident=1716 pct=55.3   # before
evicted=1 bytes=12697919
bin/mischief: pages=3101 resident=0 pct=0.0       # after
```

So the ~12–13 ms delta is the cost of faulting a 12.7 MB static binary in from
disk. Nothing a user would feel; no PERF row filed, and no profile justified by
these numbers. The felt cost of this product remains the ~5 s watchdog fold
tick already owned by `MISCHIEF-DF-59`.

## What to do first next time

- Re-run the A/B before the fix lands: `grep -c 'not wired into profile run'`
  on the current binary's finding, plus one refusal quote. If the note is gone,
  close `MISCHIEF-DF-079` with both.
- For any future cold arm on this host, reuse
  `perf/evict.py` + `perf/residency.py` (mincore) instead of declaring the arm
  unmeasurable.
- `profile run` targets must live under the product's scratch base
  (`/mnt/ssd/tmp` or `/tmp`) — `~/.hermes/cache/scratch` is refused by
  `scratch-target`, and the refusal is honest and names both bases.

Evidence: `/home/kara/.hermes/cache/scratch/mischief-d9/perf/{profile.json,warm.json,cold.json,time_profile_run.sh}`.
