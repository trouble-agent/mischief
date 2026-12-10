# mischief README health sweep — tick mischief-readme-2026-12-10-11-12-45

Lane: coding-hermes-readme (skill `coding-hermes-readme`, driven per tick brief).
Canonical checkout: `/home/kara/mischief` (scheduler row `mischief-readme`, workdir
`/home/kara/.hermes/stand-in/readme/mischief` = stand-in, not a git root).
Frozen: 2026-12-10, after the last probe below. No row or README edit was made by
this artifact's author — findings are filed, the foreman dispatches the fix.

## 1. Identity

```
git -C /home/kara/mischief rev-parse --show-toplevel   -> /home/kara/mischief
git remote -v                                          -> origin git@github.com:trouble-agent/mischief.git (fetch/push)
git rev-parse --abbrev-ref '@{upstream}'               -> origin/main
git ls-remote --symref origin HEAD                     -> ref: refs/heads/main HEAD / 92e9c4608526f8b83cfb12e8e0026ac6cfe38fe2
git rev-parse HEAD                                     -> 92e9c4608526f8b83cfb12e8e0026ac6cfe38fe2   (fast-forwarded 8dd7a2c -> 92e9c46 at tick start, 0 ahead / 1 behind)
git rev-parse origin/main                              -> 92e9c4608526f8b83cfb12e8e0026ac6cfe38fe2
sha256sum README.md                                    -> 55ca6541938b1184a747052dc405694511e356941beabe68e33fff54d20bdacb
git cat-file -p origin/main:README.md | sha256sum       -> 55ca6541938b1184a747052dc405694511e356941beabe68e33fff54d20bdacb   (worktree == published tip)
git status --porcelain                                 -> (clean at tick start and before filing)
tags: v0.1.0 (only tag). gh release list -> v0.1.0 Latest 2026-10-07T16:35:57Z (only release).
HEAD date 2026-12-09T11:57:35-05:00; README last touched 2026-12-07 23:34.
```

Re-fire classification: no row, event, or stay-in artifact for this tick existed at tick
start (`grep -c 'mischief-readme-2026-12-10'` over the board and event log = 0; no
`fire-2026-12-10*` dir in the stand-in). This is a first delivery, so the sweep is
executed fresh rather than re-verified.

Environment note: `TMPDIR=/mnt/ssd/tmp`, host loadavg 1m 14.9-16.6 during the sweep
(load gate = 12.00). Two fault-landing arms were refused by the load gate on first
attempt and passed on retry once load fell to 11.9; both readings are recorded below.

## 2. Build and version arms

```
$ make bin
toolchain: go1.26.11 from the module cache at .../golang.org/toolchain@v0.0.1-go1.26.11.linux-amd64/bin/go
           (satisfies go.mod's toolchain go1.26.11; downloaded under GOMODCACHE=/mnt/ssd/caches/hermes-go-mod)
bin: bin/mischief (mischief 92e9c4608526, toolchain go1.26.11)
rc=0

$ ./bin/mischief version            -> mischief 92e9c4608526        rc=0
$ ./bin/mischief version --json     -> {"version":"92e9c4608526","tool":"mischief"}   rc=0

$ make toolchain-check              rc=0
$ make artifact-check               -> ARTIFACT-OK: /home/kara/mischief/bin/mischief version=92e9c4608526 tool=mischief   rc=0

$ env GOMODCACHE=<empty dir> GOPROXY=off ./scripts/ensure-toolchain.sh
mischief build: Go 1.26.11 is REQUIRED but could not be obtained.
  declared by:  go.mod (toolchain go1.26.11)
  found:        go (go1.26.5)
  reason:       downloading golang.org/toolchain@v0.0.1-go1.26.11.linux-amd64 failed: ... module lookup disabled by GOPROXY=off
What to do — any one of these:
  · install Go 1.26.11 or newer ...
  · point the build at it: GO=/path/to/go1.26.11 make bin
  · pre-download it (needs net): go install golang.org/dl/go1.26.11@latest && go1.26.11 download
Nothing was built in this run: an unstamped/wrong-toolchain binary would be worse than this error.
(the existing bin/mischief was left untouched — it was NOT rebuilt here)
rc=2
```

Note on the first line of `make bin`: the documented requirement in README.md:228 is
`toolchain go1.26.9`; go.mod:5 and every build line says `go1.26.11` (finding F1).

Stale-binary caveat: `bin/mischief` at tick start was dated Dec 7 and reported
`mischief unknown` (an un-stamped direct `go build`); `make bin` restored the stamped
binary. That is a probe artifact, not a README defect, and is recorded so nobody
re-reads the first reading as drift.

## 3. Documented command matrix (Option A/B, loop, privileged surface)

```
$ HOME=<fresh> ./bin/mischief status
run_dir: <fresh>/.mischief/runs/default
state: absent
rc=1                                   (matches README:130-137 for v0.1.1+ builds)

$ ./bin/mischief status --dir <stand-in>/nodir
run_dir: <stand-in>/nodir
state: absent
rc=1

$ ./bin/mischief doctor
doctor: catalog ok loaded (19 primitives, version 6236c4d1...)
rc=0                                   (catalog resolved from cwd upward)
$ ./bin/mischief doctor --catalog-dir catalog/faults      rc=0 (identical rows)

$ ./bin/mischief doctor --self-check
rails self-checks:
  FAIL sanction_marker  ... no readable marker file at /etc/mischief-sanction ...; the marker's directory "/etc" is not
                        writable on this host — the sanctioned-run recipe for an L1 container is a reason-bearing marker at
                        $HOME/mischief-sanction plus MISCHIEF_SANCTION_FILE=$HOME/mischief-sanction pointing at it
  FAIL load_gate        rails: load_gate: host saturated, fault refused — measured loadavg 1m 14.74 >= gate 12.00
  ok   scope_ladder     every descriptor's tier inside L0..L5 (19 primitives)
rc=1                                   (--help promises "exit non-zero naming what fails": honoured)

$ ./bin/mischief plan -f catalog/experiments/ex-001-noop-detector.yaml       (no sanction)
rails: host_not_sanctioned: host "karaHermes-mde-7840hs" is not sanctioned ... nothing was written
rc=2

$ MISCHIEF_SANCTION=1 ./bin/mischief plan -f catalog/experiments/ex-001-noop-detector.yaml
plan: ex-001-noop-detector / run_id: 84c8a84cecf315c1 / ... / faults: F-008 ...   rc=0

$ MISCHIEF_SANCTION=1 ./bin/mischief plan -f ... --journal-dir <D>
rc=0; <D>/plan.jsonl == {"type":"run_planned","run_id":"84c8a84cecf315c1","seq":0,"ts":1796901618,
     "fields":{"catalog_version":"6236c4d1...","experiment":"ex-001-noop-detector","faults":"F-008","faults_count":"1",
     "kind":"plan","mode":"preview","refusals":"0","seed":"20260927","target_kind":"host","target_selector":"host:."}}

$ MISCHIEF_SANCTION=1 HOME=<fresh> ./bin/mischief plan -f catalog/experiments/ex-001-noop-detector.yaml
rc=0; `find <fresh> -mindepth 1` -> EMPTY   (AC-1 "nothing is written" verified independently)

$ printf 'sanctioned: ephemeral probe host\n' > M; MISCHIEF_SANCTION_FILE=M ./bin/mischief plan -f ...   rc=0
$ printf '# only a comment\n' > M2;         MISCHIEF_SANCTION_FILE=M2 ./bin/mischief plan -f ...
rails: host_not_sanctioned: ... marker file M2 carries no reason line (empty and comment-only markers are refusals, not warnings)
rc=2

$ MISCHIEF_SANCTION=1 ./bin/mischief arm --fault S-001 --target scratch:<S>/scratch --ttl 30s \
    --inverse-kind restore-file --inverse-params path=...,backup=... \
    --check-kind file-matches-backup --check-params path=...,backup=... \
    --catalog-dir catalog/faults --dir <S>/rundir
armed 14ad25f4c2a41098 fault=S-001 target=scratch:<S>/scratch ttl=30s dir=<S>/rundir
write-ahead: inverse + check durable in the journal (SPEC-04); serve reverts at TTL; maximum overshoot after expiry=5s (HeartbeatInterval)
rc=0

$ ./bin/mischief status --dir <S>/rundir
run_dir: <S>/rundir / boot_id: 4c422ba8245013e3 / holds: 1
  14ad25f4c2a41098 armed  fault=S-001 target=scratch:<S>/scratch ttl_remaining=-25s / proofs: 0
rc=0

$ ./bin/mischief revert --all --dir <S>/rundir            (never landed)
not-reverted 14ad25f4c2a41098 outcome=not_landed fault=S-001 detail=fault never landed (no landed record in the write-ahead
  journal); cleanup inverse ran and the target was restored, but nothing was ever injected so this proves nothing about the target (27ms)
kill switch: 0 holds reverted, 1 not_landed, wall=156ms (AC-6 budget 2s)
revert: nothing was faulted — every hold records a fault that never landed, so this sweep proves nothing about the target
rc=3                                   (matches README:410-421)

$ <arm again>; printf 'FAULTED' > <S>/scratch/config.toml
$ ./bin/mischief land --all --dir <S>/rundir2
landed 5d434c31c0651721 fault=S-001 target=scratch:<S>/scratch / landed 1 hold(s)   rc=0
$ ./bin/mischief revert --all --dir <S>/rundir2
reverted 5d434c31c0651721 outcome=reverted fault=S-001 detail=check: same (0s)
kill switch: 1 holds reverted, wall=1.649s (AC-6 budget 2s)                          rc=0
$ cat <S>/scratch/config.toml  -> original        (file restored — EFFECT read back, not just exit code)
$ ./bin/mischief status --all --dir <S>/rundir2
holds: 1 / 5d434c31c0651721 reverted ... / proofs: 1   rc=0

Revert-failure surface (deliberate failing check to force a terminal revert_failed):
$ ./bin/mischief arm --fault S-001 --check-kind file-absent --check-params path=<S>/scratch3/f --dir <S>/rundir3   rc=0
$ ./bin/mischief land --all --dir <S>/rundir3                                                                    rc=0
$ ./bin/mischief revert --all --dir <S>/rundir3
not-reverted 27aa52a2a09ac7a5 outcome=revert_failed fault=S-001 detail=inverse ok; check FAILED: present (0s)
kill switch: 0 holds reverted, 1 revert_failed, 0 not_landed, wall=4ms (AC-6 budget 2s)
rc=1
$ ./bin/mischief status --dir <S>/rundir3
holds: 0 / revert_failed: 1 (a fault may still be live) hold_ids: 27aa52a2a09ac7a5 / proofs: 1 / ...
status: a measured revert FAILED and the fault may still be live — re-run with `mischief revert --hold <id> --retry` ...
rc=1
$ ./bin/mischief status --json --dir <S>/rundir3  -> "holds": [], "revert_failed_holds":[{...,"expiry": null,...}]
$ ./bin/mischief revert --hold 27aa52a2a09ac7a5 --dir <S>/rundir3
revert: reverter: no live hold for selector: 27aa52a2a09ac7a5 (already terminal: revert_failed — re-run with --retry ...)  rc=1
$ ./bin/mischief revert --hold 27aa52a2a09ac7a5 --retry --dir <S>/rundir3
retried 27aa52a2a09ac7a5 outcome=revert_failed detail=inverse ok; check FAILED: present duration=0s   rc=1
$ ./bin/mischief revert --all --retry --dir <S>/rundir3
revert: --retry and --all are mutually exclusive (--retry re-executes ONE hold's recorded inverse)   rc=2

Daemon (two runs; each killed by the PID recorded in its own health.json):
$ ./bin/mischief serve --dir <S>/rundir4            (5s TTL hold, landed)
mischiefd: run_dir=<S>/rundir4 boot=folding health=<S>/rundir4/health.json
mischiefd: metrics=http://127.0.0.1:9464/metrics
-> after TTL: health.json {"ok": true, ... "holds":[{"status":"reverted"}], "revert_failed":0}
   and `cat <S>/scratch4/f` -> original     (watchdog reverted the landed fault)
$ ./bin/mischief serve --dir <S>/rundir3            (dir holding the terminal revert_failed hold)
-> health.json {"ok": false, ... "revert_failed":1}   (README: "the same condition the daemon grades ok:false" — holds)

$ ./bin/mischief profile list --profiles-dir catalog/profiles
auth/session-faults, batch/pipeline-resume, batch/sink-backpressure, database/durability, linux/error-handling,
mobile/api-resilience, mobile/offline-write, serverless/function-faults, storage/short-write     rc=0
   (9 profiles across the 7 classes README:48 claims)

$ ./bin/mischief profile run storage/short-write --target scratch:/tmp/mischief-profile-target --json --seed 1 \
    --dir /tmp/mischief-profile-runs --profiles-dir catalog/profiles --catalog-dir catalog/faults
   attempt 1 (unsanctioned): rc=2  rails: host_not_sanctioned ... nothing was written
   attempt 2 (MISCHIEF_SANCTION=1): rc=2  profile run: rails: load_gate: host saturated, fault refused — loadavg 1m 14.86 >= 12.00
   attempt 3 (MISCHIEF_SANCTION=1, load 11.90): rc=0  outcome "passed";
     stdout is ONE pure JSON document (mischief.finding/v1); the human line
     "profile run: passed — journal /tmp/mischief-profile-runs/<run>/profile.jsonl" goes to STDERR.
$ ./bin/mischief profile compare <run-a> <run-b>
compare: storage/short-write (mischief.compare/v1) / transitions: 0 changed, 1 unchanged of 1 step(s)   rc=0

$ ./bin/mischief audit
drop-in: /etc/sudoers.d/mischief installed=false matches_verb_table=false
condition: not_installed / helper manifest ... installed=false / setuid binaries in prefix: none / verbs (9): ...
rc=0                                   (matches the README exit/condition table, row 0/not_installed)
$ ./bin/mischief audit --json          rc=0, condition "not_installed", 9 verbs, pure JSON on stdout

$ ./bin/mischief install --dry-run
DRY-RUN PLAN (nothing executed) install: 3 action(s)
ADVISORY: /etc/sudoers.d/mischief requires root (sudo install) — ...
  mkdir /var/lib/mischief ...
  write /etc/sudoers.d/mischief mode=0440 bytes=753 — sudoers drop-in ... (8 sudo verbs, 4 wildcard)
  write /var/lib/mischief/helper-manifest.json mode=0644 bytes=2439 ...
rc=0
$ ./bin/mischief uninstall --dry-run   -> DRY-RUN PLAN uninstall: 3 action(s) ... rmdir /var/lib/mischief (rmdir: refuses on residue)  rc=0
$ ./bin/mischief retention --runs-dir <S>/rundir4   -> DRY-RUN PLAN retention: 0 action(s) / (nothing to do)   rc=0
   (note: the flag is -runs-dir, not -dir; `retention --dir X` prints usage and exits 2 — probe correction, not a defect)

$ make docs-check
toolchain: ... go1.26.11 ...   /   bin: bin/mischief (mischief 92e9c4608526, toolchain go1.26.11)
python3 tools/check_row_drift.py
row-drift: scanned 2 prose file(s), resolved 31 row reference(s) against 308 board rows
row-drift: PASS — no closed row cited as current behaviour
python3 tools/gen-docs.py --check
OK — 0 stale twin(s)
python3 tools/check_cli_table.py
PASS plan (6 flags) ... PASS version (0 flags)
cli-table: PASS — 24 command(s), 0 mismatch(es), 0 warning(s)
rc=0
```

`docs/BATTERY-PARITY.md`, `docs/TEST-PLANE.md`, `catalog/profiles/README.md`,
`skills/mischief-usage/SKILL.md`, `probe/RESULTS.md`, `internal/reverter/owner.go`,
`internal/daemon` all exist at the tip. Backtick-form path references in README:
20 candidates, 0 real misses (4 non-path tokens: `.mischief/runs/default/boot.json`,
`D/plan.jsonl`, `mischief.finding/v1`, `trouble-agent/mischief`).

Links: `readme-link-check.py /home/kara/mischief` -> local_links=8 external_links=2,
local_missing=0 external_non_200=0 (line 8 and line 9 both HTTP 200).
Anchors: `check-md-anchors.py README.md` -> anchors_checked=0 broken=0 (the README has
no in-document fragment links; the prose backtick paths were checked separately above).
No badges are present, so there is no badge endpoint to grade.

Numeric claims re-measured at this tip:
```
find internal/catalog -name '*.go' | xargs wc -l   -> 1926        (README:11 "~1,926 lines of Go")
docs/FAULT-CATALOG.md layer totals                 -> P14 S14 R12 F16 N18 C12 I23(=14 primitives + 9 simulated) T4
docs/FAULT-CATALOG.md table rows                   -> 113         (README:43 "104 ... plus 9 simulated ... 113 rows total")
catalog/profiles/*.yaml                            -> 9 files, 7 class dirs  (README:48 "9 shipped across 7 classes")
sqlite3 ~/.hermes/scheduler.db "select ... where name like 'mischief%'" -> 11 rows (README:53 / docs/LANES.md 11 rows)
```

## 4. Release boundary (Option A) — executed against the published asset

```
$ gh release download v0.1.0 -R trouble-agent/mischief -p checksums.txt
f07e790582e7d9fc8abaed3d9ffecf868439580a5d1c86ac60e184143b801a32  mischief_v0.1.0_linux_amd64.tar.gz
5f2db140db1d6afbe23ea612d1a6c978df1e58efc77282f40c7cc381e81eb16e  mischief_v0.1.0_linux_arm64.tar.gz
$ sha256sum mischief_v0.1.0_linux_amd64.tar.gz
f07e790582e7d9fc8abaed3d9ffecf868439580a5d1c86ac60e184143b801a32  mischief_v0.1.0_linux_amd64.tar.gz
   == the sha256 quoted in README.md:95 (accurate)
$ tar -tzvf ... -> LICENSE, README.md, libfault-anchored.so (0755), mischief (0755)   (README:76-82 "four files")
$ grep "mischief_v0.1.0_linux_amd64.tar.gz" checksums.txt | sha256sum -c -
mischief_v0.1.0_linux_amd64.tar.gz: OK            rc=0
$ sha256sum -c checksums.txt
mischief_v0.1.0_linux_amd64.tar.gz: OK
mischief_v0.1.0_linux_arm64.tar.gz: FAILED open or read ... WARNING: 1 listed file could not be read   rc=1
   (exactly the trap README:72 warns about — the warning is accurate)

$ env HOME=<fresh> ./mischief status          # published v0.1.0 asset, extracted outside any checkout
run_dir: <fresh>/.mischief/runs/default
boot_id: 8d8c7fc3b19cf6b2
holds: 0
proofs: 0
rc=0
wrote: <fresh>/.mischief/runs/default/boot.json, <fresh>/.mischief/runs/default/reverter.jsonl
$ ./mischief version   -> mischief v0.1.0
```
The prose around this block (README:91-97, 138-140) describes v0.1.0 exactly as
measured. The fenced block itself carries one line the binary does not print (F3).

Shim-path claim: `grep -rn 'mischief-shim' --include='*.go'` -> `internal/backend_signal/shim.go:94:
"/tmp/mischief-shim/libfault-anchored.so"` and `shim.go:105: exec.Command("cc","-shared","-fPIC","-O2","-o",so,src,"-ldl")`
— README:199-215 ("checks exactly one prebuilt location", "compiles the shim itself ...
`cc -shared -fPIC -O2 … -ldl`") is accurate.

## 5. Findings filed this sweep

**F1 (P4) go.mod toolchain declaration drift.** `go.mod:5` = `toolchain go1.26.11`;
`make bin` and `scripts/ensure-toolchain.sh` both name `go1.26.11`. The README states
`toolchain go1.26.9` at README.md:228 and `(Go 1.26.9 or newer)` at README.md:247.
The pin was bumped to 1.26.11 by RELEASE-018's fix; the two README references were not
updated with it.

**F2 (P4) `make docs-check` is described as two gates, the target runs three.**
README.md:264-266: "It runs `row-drift` and `python3 tools/gen-docs.py --check`".
`Makefile:73-76` runs `tools/gen-docs.py --check` AND `tools/check_cli_table.py`
(DOC-35 CLI-table gate), and the exit-1 explanation in the README covers only stale
twins plus current-status rows, not verb/flag drift against `skills/mischief-usage/SKILL.md`.

**F3 (P5) the v0.1.0 transcript block contains a line the binary never prints.**
README.md:105 carries `status_exit=0` inside the fenced output block introduced by the
README-14 fix; the published asset's `status` prints five lines and no such line (probe
above). `status_exit` occurs nowhere in the product source — its only other occurrence
is the earlier audit's own wrapper transcript.

**F4 (P5) malformed emphasis leaves a stray `****` in a section heading line.**
README.md:199: `**About the shim \`.so\` — where mischief actually looks.**** The tarball ships a prebuilt`
— the bold run is opened once and closed twice, so the sentence renders with an empty
bold span / stray asterisks.

**F5 (P5) the Docs table omits three reader-facing docs, two of which are cited in prose.**
The table (README.md:40-55) lists 11 entries and omits `docs/CATALOG.md` (the developer
guide for `internal/catalog`, the package README:11 advertises), `docs/BATTERY-PARITY.md`
(cited in prose at README:47) and `docs/TEST-PLANE.md` (cited in prose at README:183).
`docs/CATALOG.md` is referenced nowhere in the README at all.

Dedupe (whole-board search, 308 decoded rows, by symptom token, not by id):
`status_exit` = 0 rows; Docs-table/CATALOG/BATTERY-PARITY/TEST-PLANE = 0 rows;
markdown-emphasis = 0 rows; docs-check family = DOC-39 (doctor --catalog-dir, fixed),
DOC-24-R3 (row-drift red), DOC-22-R2 / DOC-20-R2 / DOC-20-R2-R2 (skills CLI table) — all
complete and none covering the README description of the target's own steps; toolchain
family = 10 complete rows (SEC-001, RELEASE-005..009, RELEASE-018, MISCHIEF-DF-69,
QA-MISCHIEF-003, QA-MISCHIEF-FOREMAN-2) — RELEASE-018 filed the go.mod bump and is the
row whose fix left the README behind, none covers the README text.

Doc severity: every row above is filed at P4/P5 by the 2026-09-30 doc-severity ruling.
No documented command in this README destroys or loses data, so the P1 exception is not
invoked.

## 6. Not verified this sweep (stated, not hidden)

- `mischief selftest --all` and `--primitive <id>`: NOT run. It is a fault-landing verb
  and SPEC-13 restricts mischief's own selftest/battery runs to an ephemeral sanctioned
  host; this checkout is the fleet's main host, and the host was also over the load gate.
  Only `--help` (flag shape) was read.
- `battery`, `chaos`, `sim`, `plane` landing arms: NOT run (same fault-landing/sanction
  restriction). Their existence and flag shape are covered by
  `python3 tools/check_cli_table.py` (24 commands, 0 mismatches) — that is a T2 reading,
  not a run.
- Cold stranger build with an empty module cache and network: NOT run. The build legs
  exercised were the warm-cache `make bin` (T3) and the offline empty-cache refusal (T2/T3
  for the refusal contract only). `make bin` under a brand-new `$HOME` with a truly cold
  cache would additionally re-download the toolchain and every module.
- `docs/` page contents beyond path existence and the three counts re-measured above:
  out of scope for a README sweep.

## 7. Trace markers

ch:trace row=README-15 spec=README.md#option-b--build-from-source wave=none:serial-tick test=none:doc-audit-no-arm doc=README.md prompt=~/.hermes/skills/coding-hermes/coding-hermes-readme/SKILL.md evidence=.coding-hermes/audits/mischief-readme-2026-12-10-11-12-45/audit-evidence.md witness=none:go-mod-reading-captured-in-evidence-artifact verdict=none:open-finding commit=none:open memory=/project/mischief/readme-audit/2026-12-10-11-12-45

ch:trace row=README-16 spec=README.md#option-b--build-from-source wave=none:serial-tick test=none:doc-audit-no-arm doc=README.md prompt=~/.hermes/skills/coding-hermes/coding-hermes-readme/SKILL.md evidence=.coding-hermes/audits/mischief-readme-2026-12-10-11-12-45/audit-evidence.md witness=none:makefile-reading-captured-in-evidence-artifact verdict=none:open-finding commit=none:open memory=/project/mischief/readme-audit/2026-12-10-11-12-45

ch:trace row=README-17 spec=README.md#install wave=none:serial-tick test=none:doc-audit-no-arm doc=README.md prompt=~/.hermes/skills/coding-hermes/coding-hermes-readme/SKILL.md evidence=.coding-hermes/audits/mischief-readme-2026-12-10-11-12-45/audit-evidence.md witness=release:v0.1.0 verdict=none:open-finding commit=none:open memory=/project/mischief/readme-audit/2026-12-10-11-12-45

ch:trace row=README-18 spec=README.md#install wave=none:serial-tick test=none:doc-audit-no-arm doc=README.md prompt=~/.hermes/skills/coding-hermes/coding-hermes-readme/SKILL.md evidence=.coding-hermes/audits/mischief-readme-2026-12-10-11-12-45/audit-evidence.md witness=none:rendered-markdown-typo-no-external-witness verdict=none:open-finding commit=none:open memory=/project/mischief/readme-audit/2026-12-10-11-12-45

ch:trace row=README-19 spec=README.md#docs wave=none:serial-tick test=none:doc-audit-no-arm doc=README.md prompt=~/.hermes/skills/coding-hermes/coding-hermes-readme/SKILL.md evidence=.coding-hermes/audits/mischief-readme-2026-12-10-11-12-45/audit-evidence.md witness=none:repo-doc-inventory-captured-in-evidence-artifact verdict=none:open-finding commit=none:open memory=/project/mischief/readme-audit/2026-12-10-11-12-45
