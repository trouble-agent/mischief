# mischief dogfood — 2026-12-07 (refresh since 6417d15)

Tick: `mischief-foreman-2026-12-07-17-17-48` (RELEASE-013-DOGFOOD)
Product: `mischief`
Worktree: `/home/kara/worktrees/mischief-RELEASE-013-DOGFOOD` (branch `wt/RELEASE-013-DOGFOOD`, base `04150be`)
Previous dogfood record: `docs/dogfood/2026-11-29-profile-real-use.md` (tested commit `6417d15`).

## Purpose

`docs/dogfood/` is stale since 2026-11-29 while the product surface grew. This
refresh exercises the current CLI (catalog/profiles corpus, doctor, identity)
on the live tree and names the product-path delta since `6417d15`.

## 1. Build proof

Command run in the worktree:

```
$ env -u GOTMPDIR go build -o /tmp/mischief-df-1748 ./cmd/mischief
rc=0
```

A second build via the documented target also succeeded and produced the
stamped identity binary:

```
$ env -u GOTMPDIR make bin
toolchain: go1.26.11 from the module cache at
  /mnt/ssd/caches/hermes-go-mod/golang.org/toolchain@v0.0.1-go1.26.11.linux-amd64/bin/go
  (satisfies go.mod's toolchain go1.26.11; downloaded under
  GOMODCACHE=/mnt/ssd/caches/hermes-go-mod)
bin: bin/mischief (mischief 04150bee0d04, toolchain go1.26.11)
rc=0
```

Focused checks (per worker rules; the full `go test ./...` gate is the
foreman's, not this worker's):

```
$ env -u GOTMPDIR go vet ./...
(no output)
rc=0
```

```
$ python3 tools/gen-docs.py --check
OK — 0 stale twin(s)
rc=0
```

```
$ python3 tools/check_cli_table.py
PASS plan (6 flags)
... (24 commands, all PASS)
cli-table: PASS — 24 command(s), 0 mismatch(es), 0 warning(s)
rc=0
```

(`check_cli_table.py` requires a built `bin/mischief`; it refused with
`binary not found` until `make bin` ran — that refusal is part of the honest
sequence above.)

## 2. Real captured output

All output below is verbatim from the runs in this worktree. Nothing is
invented.

### 2a. Identity — `version --json`

The ad-hoc build (no ldflags stamp) reports the honest unknown:

```
$ /tmp/mischief-df-1748 version --json
{"version":"unknown","tool":"mischief"}
rc=0
```

The stamped `make bin` build carries the commit identity:

```
$ bin/mischief version --json
{"version":"04150bee0d04","tool":"mischief"}
rc=0
```

### 2b. Catalog/profiles surface — `profile list`

```
$ /tmp/mischief-df-1748 profile list
auth/session-faults
batch/pipeline-resume
batch/sink-backpressure
database/durability
linux/error-handling
mobile/api-resilience
mobile/offline-write
serverless/function-faults
storage/short-write
rc=0
```

Nine live profiles across seven application classes. The corpus also ships a
schema README: `catalog/profiles/README.md` ("Testing profiles — schema
(`mischief.profile/v1`)"), which documents that `profile list` reads the tree
two levels deep (`<class>/<name>.yaml`) and never walks recursively.

One profile on disk, verbatim head:

```
$ head -40 catalog/profiles/linux/error-handling.yaml
schema: mischief.profile/v1
name: error-handling
class: linux
version: 1.0.0
seed: 7
summary: Detect swallowed errors and incomplete input in controlled processes.
steps:
  - id: interrupted-write
    fault: S-020
    probe: errno-handled
    cause_class: error-handling:errno-swallowed
  - id: broken-pipe
    fault: S-021
    probe: errno-handled
    cause_class: error-handling:errno-swallowed
  - id: no-space
    fault: S-022
    probe: errno-handled
    cause_class: error-handling:errno-swallowed
  - id: access-denied
    fault: S-023
    probe: errno-handled
    cause_class: error-handling:errno-swallowed
  - id: partial-input
    fault: S-024
    probe: errno-handled
    cause_class: error-handling:errno-swallowed
cause_classes:
  error-handling:errno-swallowed:
    hint: Retry interrupted operations and partial reads, and report unrecoverable errors rather than claiming success.
```

### 2c. Doctor probe (read-only, no sanction)

```
$ /tmp/mischief-df-1748 doctor
doctor: catalog ok loaded (19 primitives, version 6236c4d15809179c12c1e514ea4b8509784652c3ec34cc5f9bf25b5c38ad9412)
ID       NAME                   BACKEND  TIER   CAPABILITY             STATUS                   SELFTEST MATURITY
C-009    rolling-replacement    docker   L3     docker                 ready                    unknown  L1-only
F-008    file-truncate-under-li fs       L0 (co none                   ready                    unknown  L1-only
F-009    file-replaced-under-li fs       L0 (co none                   ready                    unknown  L1-only
I-002    dependency-cold-return docker | sim L3 / L docker                 ready                    unknown  L1-only
N-001    network-partition      net      L2     NET_ADMIN              capability_unavailable ( unknown  L1-only
N-012    http-error-injection   proxy    L0     none                   ready                    unknown  L1-only
P-001    stop-process           sig      L1     none                   ready                    unknown  L1-only
P-020    power-loss-instant     sig      L1     none                   ready                    unknown  L1-only
R-001    memory-max-squeeze     scope    L1     cgroup2                ready                    unknown  L1-only
S-001    write-eio              shim     L1     none                   ready                    unknown  L1-only
S-004    short-write            shim     L1     none                   ready                    unknown  L1-only
S-010    fsync-lie              shim     L1     none                   ready                    unknown  L1-only
S-011    torn-write             fs       L0     none                   ready                    unknown  L1-only
S-020    eintr                  shim     L1     none                   ready                    unknown  L1-only
S-021    epipe                  pipe     L1     none                   ready                    unknown  L1-only
S-022    enospc                 shim     L1     none                   ready                    unknown  L1-only
S-023    eacces                 fs       L1     none                   ready                    unknown  L1-only
S-024    partial-stdin          stdin    L1     none                   ready                    unknown  L1-only
T-001    clock-jump-forward     shim     L1     none                   ready                    unknown  L1-only
note: capability "NET_ADMIN": registry reports capability_unavailable
note: capability "cgroup2": registry reports ready
note: capability "docker": registry reports ready
privileged surface (SPEC-11):
  privileged posture NET_ADMIN: absent — sudoers drop-in not installed (expected /etc/sudoers.d/mischief) — run `mischief install`
  privileged posture cgroup2: available
    note: helper manifest absent at /var/lib/mischief/helper-manifest.json (nothing installed — healthy pre-install state)
  privileged posture docker: available
    note: helper manifest absent at /var/lib/mischief/helper-manifest.json (nothing installed — healthy pre-install state)
  note: helper manifest absent at /var/lib/mischief/helper-manifest.json (nothing installed — healthy pre-install state)
rc=0
```

(Column truncation of long primitive names/parentheticals is the tool's own
table width behavior, reproduced verbatim. Doctor is read-only and passed with
exit 0 on this unsanctioned host, correctly reporting the healthy
pre-install state.)

### 2d. Expected unsanctioned refusals (fail-closed, documented not fought)

SPEC-13 sanction gate — `profile run` is a landing verb and refuses exit 2 on
this unsanctioned host. Nothing was written and no sanction marker was
created:

```
$ touch /tmp/mischief-df-probe-scratch.txt
$ /tmp/mischief-df-1748 profile run linux/error-handling --target scratch:/tmp/mischief-df-probe-scratch.txt
rails: host_not_sanctioned: host "karaHermes-mde-7840hs" is not sanctioned for mischief (SPEC-13): no readable marker file at /etc/mischief-sanction (override with MISCHIEF_SANCTION_FILE) carrying a reason line, and MISCHIEF_SANCTION is not set to "1" — mischief runs only on an ephemeral sanctioned host; nothing was written
rc=2
```

Protected-target structural refusal — pid 1 refuses unconditionally before
any other gate:

```
$ /tmp/mischief-df-1748 profile run linux/error-handling --target pid:1
profile run: target pid 1 is structurally excluded and refuses unconditionally (exit 2)
rc=2
```

Post-run ground truth that no sanction state exists on this host:

```
$ ls -la /etc/mischief-sanction ~/mischief-sanction ~/.mischief-sanction
ls: cannot access '/etc/mischief-sanction': No such file or directory
ls: cannot access '/home/kara/mischief-sanction': No such file or directory
ls: cannot access '/home/kara/.mischief-sanction': No such file or directory
```

## 3. Product-path delta since 6417d15

Command (run in the worktree, exactly as specified):

```
$ git diff --name-only 6417d15..origin/main -- . ':!.coding-hermes' ':!.github' ':!.gitignore'
```

**49 product paths changed** since `6417d15`. Breakdown by area:

| Area | Files | What grew |
|---|---|---|
| `catalog/profiles/` | 8 | schema README + 7 new profiles (auth, batch×2, mobile×2, serverless, storage) — the corpus went from 2 profiles to 9 across 7 classes |
| `cmd/mischief/` | 6 | profile surface (`profile.go`+tests incl. `profile_load_gate_test.go`), `qa_serve.go`+test, `main.go` |
| `internal/profile/` | 5 | executor + findingschema package (`findingschema.go`) + tests |
| `internal/doctor/` | 4 | checks.go, doctor.go, rails_test.go, seams_test.go — doctor checks/rails/seams |
| `internal/backend_docker/` | 3 | docker.go + live/scratchaudit tests |
| `internal/sanction/` | 2 | sanction.go + `home_residue_test.go` |
| `internal/backend_net/`, `internal/daemon/` | 2 | proxy_test.go, daemon_test.go |
| `docs/` | 8 | dogfood records (4), PRD v0.1 (2), operator reference, RELEASE.md |
| `tools/` | 6 | gen-docs.py + test, registry-drift + verdict-export checkers, verdict export script |
| top-level | 5 | Makefile, README.md, go.mod, scripts/bunker-qa-mischief.sh, skills/mischief-usage/SKILL.md |

(Sum of the rows above is 49 — every delta path is accounted for; go.mod is
one of the five top-level entries.)

Release context: the 2026-12-07 releng pass (board commit `684ff04`) recorded
**RELEASE-013 as NO-CUT v0.2.0** — owner cut authorization was not granted —
with release candidate **`f0136d7`** named (11 product paths since `fb3683a`
at that time; the delta above is the fuller product delta since the last
dogfood-tested commit `6417d15`). `docs/RELEASE.md` on origin/main also
records the v0.2.0 toolchain security blocker (archives MUST be built with
Go ≥ 1.26.11; this worktree's builds used toolchain go1.26.11, satisfying
`go.mod`).

## 4. Honest notes — named gaps (sanction-gated, NOT worked around)

No sanction was set, faked, or overridden in any form during this run. The
following product paths could not be exercised end-to-end on this
unsanctioned host and remain **named gaps**:

- **`profile run` full pass** — sanction gate refuses (exit 2, captured
  above). Listing/inspecting profiles is exercised; grading a target end to
  end (finding printed, exit 0/1/3 contract) is not. The new
  `internal/profile/findingschema` output shape was therefore not observed
  live — only its tests' existence in the delta.
- **`arm` / `land` / `revert` / `selftest` / `battery` / `sim`** — all
  sanction-gated landing verbs; refused by design here. None were attempted
  beyond reading `--help`.
- **Load gate (AC-8)** — refuses only on a saturated host at fault-landing
  verbs; with no sanctioned host, the measured-numbers-against-gate refusal
  path was not exercised live (`profile_load_gate_test.go` covers it in the
  unit suite, which this worker did not run per the focused-checks rule).
- **`mischief install` privileged postures** — doctor shows the healthy
  pre-install state; installing sudoers drop-ins on this shared host is out
  of scope for a dogfood refresh and was not attempted.
- **`serve` / `plane` verbs** — daemon and bunker test-plane evidence paths
  untouched; unchanged since earlier dogfood records, no delta in
  `cmd/mischief` suggests they broke, but they were not re-run here.

## Verdict

Build, identity, profile corpus listing/inspection, and the read-only doctor
probe all pass on the live tree at base `04150be`; both fail-closed refusal
paths (SPEC-13 sanction, pid-1 structural) behave exactly as documented.
The product-path delta since the last dogfood-tested commit is 49 paths,
dominated by the profiles corpus (2→9 profiles) and the profile
executor/finding-schema surface — exactly the growth this refresh was filed
to cover.
