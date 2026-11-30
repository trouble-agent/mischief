# MISCHIEF-DF-079 — stale AC-8 load-gate note removed from profile findings

- Row: MISCHIEF-DF-079 (P2)
- Worker branch: `wt/MISCHIEF-DF-079`
- Worktree: `/home/kara/worktrees/mischief-MISCHIEF-DF-079`
- Base: `6559c38`; origin/main advanced by docs/board-only commits during this
  run (board/waves only, no code overlap; not rebased, per the worker contract)
- Date: 2026-11-30 (probes at 08:4x–08:52Z)
- Fixing commit: `156ec0ec438411838e19032edd95177caca1f238`

`156ec0ec438411838e19032edd95177caca1f238` carries the code, test, doc
correction and this evidence report. Because a commit cannot contain its own
hash, a follow-up provenance commit backfills that exact sha into this line at
the branch tip; `git merge-base --is-ancestor 156ec0e HEAD` is 0, and that
commit is the tree to grade.

## What changed

1. `internal/profile/executor.go` — `runNotes()` no longer appends the
   unconditional false note claiming the AC-8 load gate is absent. The gate IS
   wired: `cmd/mischief/profile.go` `profileLoadGateCheck()` consults
   `rails.NewLoadGate` at `doctor.LoadThreshold` 12.0 / `PSIThreshold` 50.0
   before any run dir is created, and `cmd/mischief/profile_load_gate_test.go`
   pins both arms (MISCHIEF-RV-005).
2. `internal/profile/executor_test.go` — new
   `TestRunNotesNeverClaimTheLoadGateIsMissing` pins the exact emitted notes
   slice (the scratch-scenario note and the S-004 minimum-tier note) and fails
   if any note mentions the load gate / "not wired".
3. `cmd/mischief/profile_load_gate_test.go` — `TestProfileRunHealthyLoadProceedsPastTheGate`
   (the healthy/admit arm) now also unmarshals `notes` and fails if the
   emitted finding claims the gate is absent. This is the below-gate direction
   pinned at the CLI surface.
4. `docs/dogfood/2026-11-29-profile-sanctioned-run.md` — dated correction
   (2026-11-30, MISCHIEF-DF-079) that keeps what the 2026-11-29 run actually
   disclosed (the evidence sample is untouched) and records that the gate was
   present at the time; the false claim is no longer stated as product truth.

No board files edited. QA-MISCHIEF-008 (UI detector gap), QA-MISCHIEF-002-R2
(TTL recurrence) and the act-runner rows are untouched.

## AC 1 — no Go source claims the gate is absent

Command (in the fixing tree):

```
grep -rn "not wired into profile run" --include=*.go internal/ cmd/
```

Output: (empty) — exit code **1**, no matches.

## RED proofs (new tests fail on the pre-fix file)

Reverting only `internal/profile/executor.go` to HEAD (false note restored),
then restoring the fix (single-file swap; nothing else touched):

```
env -u GOTMPDIR go test ./internal/profile -run TestRunNotesNeverClaimTheLoadGateIsMissing -count=1
```

```
--- FAIL: TestRunNotesNeverClaimTheLoadGateIsMissing (0.01s)
    executor_test.go:460: notes = ["target is an L0 scratch path: the executor spawns its own reference writer, so the probe grades mischief's reference write loop, not an external program" "S-004 declares minimum tier L1; the scope ladder and the AC-19 selftest rail are NOT enforced by profile run (the selftest harness lands the same primitives on L0 scratch by the same posture)" "the AC-8 load gate is not wired into profile run in this build"] (want exactly 2 declared disclosures: ["target is an L0 scratch path: the executor spawns its own reference writer, so the probe grades mischief's reference write loop, not an external program" "S-004 declares minimum tier L1; the scope ladder and the AC-19 selftest rail are NOT enforced by profile run (the selftest harness lands the same primitives on L0 scratch by the same posture)"])
FAIL
FAIL	github.com/trouble-agent/mischief/internal/profile	0.012s
```

rc=1. Post-restore, the same test:

```
=== RUN   TestRunNotesNeverClaimTheLoadGateIsMissing
--- PASS: TestRunNotesNeverClaimTheLoadGateIsMissing (0.01s)
PASS
ok  	github.com/trouble-agent/mischief/internal/profile	0.016s
```

The CLI-level assertion was RED-proved the same way (pre-fix executor.go,
healthy seam test):

```
--- FAIL: TestProfileRunHealthyLoadProceedsPastTheGate (0.01s)
    profile_load_gate_test.go:100: healthy-load finding note claims the AC-8 load gate is absent, but this run passed it: "the AC-8 load gate is not wired into profile run in this build"
FAIL
FAIL	github.com/trouble-agent/mischief/cmd/mischief	0.019s
```

rc=1, then the fix was restored and the test passed (see below).

## Focused gates (fixing tree)

| command | rc |
|---|---|
| `env -u GOTMPDIR go build ./...` | 0 |
| `env -u GOTMPDIR go vet ./internal/profile/... ./cmd/mischief/` | 0 |
| `env -u GOTMPDIR go test ./internal/profile/... -count=1` | 0 (`ok ... 2.388s`) |
| `env -u GOTMPDIR go test ./cmd/mischief -run 'TestProfileLoadGate\|TestProfileRunHealthyLoadProceedsPastTheGate\|TestProfileErrnoCLI' -count=1` | 0 (`ok ... 0.461s`) |
| `env -u GOTMPDIR go test ./cmd/mischief -run TestProfileRunSaturatedHostRefusesBeforeLanding -count=1` | 0 |
| `env -u GOTMPDIR go test ./internal/profile -run TestRunNotesNeverClaimTheLoadGateIsMissing -count=1` | 0 |

`TestProfileErrnoCLI` PASSED, so the python3/jsonschema dependency was present
on this host; QA-MISCHIEF-010 was neither exercised as a failure nor fixed here.

Below-gate seam evidence (test injects a healthy load reading; ambient load is
irrelevant to this arm):

```
=== RUN   TestProfileRunHealthyLoadProceedsPastTheGate
profile run: inconclusive — journal /mnt/ssd/tmp/TestProfileRunHealthyLoadProceedsPastTheGate1065596340/002/934afeaddf554a05/profile.jsonl
--- PASS: TestProfileRunHealthyLoadProceedsPastTheGate (0.01s)
PASS
ok  	github.com/trouble-agent/mischief/cmd/mischief	0.010s
```

## Live above-gate probe (real binary, real paths)

Binary built from this worktree:
`env -u GOTMPDIR go build -o bin/mischief ./cmd/mischief` (rc=0).

Target/runs dirs created under
`/home/kara/.hermes/cache/scratch/mischief-20261130-0746/{target,runs}`.
Measured `TMPDIR` on this host is `/mnt/ssd/tmp`, so that requested path is
outside the product's accepted scratch base — irrelevant for this arm because
the load gate refuses before requirements/target grading run.

`/proc/loadavg` immediately before: `28.09 32.38 34.44 18/4271 1837774`.

Command (exactly as run, from the worktree):

```
MISCHIEF_SANCTION=1 ./bin/mischief profile run storage/short-write \
  --target scratch:/home/kara/.hermes/cache/scratch/mischief-20261130-0746/target/short-write.bin \
  --dir /home/kara/.hermes/cache/scratch/mischief-20261130-0746/runs \
  --catalog-dir catalog/faults --profiles-dir catalog/profiles --json
```

Output (stderr; stdout empty), rc **2**:

```
profile run: rails: load_gate: host saturated, fault refused — measured loadavg 1m 26.99 >= gate 12.00
```

Nothing landed: `ls -la .../runs` lists only `.` and `..` (no run id subdir, no
journal, no finding).

`/proc/loadavg` after the probe/tests at 08:52:41Z: `22.42 26.98 31.77`.

## Live below-gate probe — HOST-CONDITION-OUTSTANDING

The host never dipped below the 12.00 gate during the window (lowest observed
1m: 22.42). The live below-gate run was therefore NOT performed; the seam test
above is the below-gate evidence (rc=0, and it now asserts the emitted notes
omit the gate claim). To close this leg live, re-run the same command at
loadavg 1m < 12: expect the sanctioned headline to proceed to a graded finding
and `notes[]` to contain exactly the scratch-scenario and S-004 tier notes.

## Corrected doc excerpt

`docs/dogfood/2026-11-29-profile-sanctioned-run.md` now reads (section "What
the run itself discloses (in-band, honest)"):

> finding.json carried three notes at the time of this run: the scratch target
> grades mischief's own reference writer (not an external program); the scope
> ladder and AC-19 selftest rail are not enforced by `profile run`; and a stale
> note claiming the AC-8 load gate was absent. The first two are accurate
> disclosures of this build's limits. The third was wrong: it came from an
> unconditional hardcoded string in `internal/profile/executor.go`'s
> `runNotes()`, not from the product's runtime behaviour.
>
> **Correction (2026-11-30, MISCHIEF-DF-079):** the AC-8 load gate IS wired into
> `profile run` — `cmd/mischief/profile.go` calls `profileLoadGateCheck` at the
> doctor's thresholds (`LoadThreshold` 12.0 / `PSIThreshold` 50.0) before any
> run dir is created or fault landed, pinned by
> `cmd/mischief/profile_load_gate_test.go` (landed by MISCHIEF-RV-005). A
> saturated host is refused with the rails' `load_gate` refusal and exit 2,
> nothing written; a healthy host proceeds past the gate. The stale note is now
> removed from `runNotes()`, and the emitted notes list is pinned by
> `internal/profile/executor_test.go`'s
> `TestRunNotesNeverClaimTheLoadGateIsMissing`. The 2026-11-29 `finding.json`
> sample under the evidence directory remains what that run actually emitted;
> this correction records that the shipped gate was present at the same time.

## Residuals

- The historical 2026-11-29 evidence sample
  (`.coding-hermes/evidence/mischief-dogfood-2026-11-29-05-53-32-d2/shim/finding.json`)
  still contains the note: it is what that run emitted. It was deliberately not
  rewritten; the dated correction in the record carries the truth.
- The live below-gate leg is outstanding on host load (above).
- `docs/dogfood/2026-11-29-load-gate-note.md` (the discovery record) is
  historical and untouched; its fix direction describes exactly this change.
