# mischief documentation gap audit — evidence transcript

- tick: mischief-perf-2026-12-08-01-10-27 (docs lane; tick header names lane prefix `-perf-`, run as `mischief-docs`)
- audited tip: 1496d98107c9bc204cee4434a88d678dc39759f4 (origin/main, fast-forwarded from behind-by-1 at tick start; working tree clean)
- probe root: /home/kara/mischief (canonical checkout, after `git pull --ff-only origin main`)
- prior deliveries of this tick: none (census: grep of board events/tasks for `2026-12-08` and `mischief-perf-2026-12-08` found no tick-naming trail for this tick)
- all commands below were captured unedited; rc = exit status of the probed command on the next line, not of a pipeline stage.

## 1. Preflight

```
$ git -C /home/kara/mischief status --porcelain=v1 -b
## main...origin/main [behind 1]
$ git -C /home/kara/mischief pull --ff-only origin main
Updating 8cba77a..1496d98  (board + QA evidence additions by the QA lane; fast-forward, no local writes)
$ cd /home/kara/mischief && bin/mischief version
mischief 1496d98107c9
rc=0
```

## 2. Repo's own gates first

```
$ make bin
bin: bin/mischief (mischief 1496d98107c9, toolchain go1.26.11)
rc=0
$ make docs-check registry-drift
OK — 0 stale twin(s)
cli-table: PASS — 24 command(s), 0 mismatch(es), 0 warning(s)   [24 verbs x per-verb flags PASS lines elided]
registry census: 0 mismatches over 1 non-terminal task(s)
row-drift: clean (no output)
rc=0
```
Guarded by the repo's own gates (not re-audited here): HTML twins, CLI verb/flag table parity vs skills/mischief-usage/SKILL.md, closed-row-status drift, gitreins registry drift.

## 3. Surface derivation

Env keys read by Go source (call sites, comment-stripped: probe-surface-20261208.py at the stand-in):
- direct literals: GOTMPDIR, HOME, PATH, XDG_RUNTIME_DIR
- via constants/literal grep: MISCHIEFD_METRICS_ADDR, MISCHIEFD_TEST_OWNER_CHILD_DIR (tests only), MISCHIEF_QA_PORT, MISCHIEF_QA_RUN_DIR, MISCHIEF_QA_SERVE, MISCHIEF_REVERTER_DETACH_MODE, MISCHIEF_REVERTER_DIR, MISCHIEF_REVERTER_EXPIRY, MISCHIEF_REVERTER_HOLD, MISCHIEF_REVERTER_SYSTEMD_RUN_FAKE (tests only), MISCHIEF_SANCTION, MISCHIEF_SANCTION_FILE, TMPDIR
- HTTP surface: /metrics on MISCHIEFD_METRICS_ADDR (internal/daemon/metrics.go), sim backend mux (backend_sim).
- catalog census: catalog/faults/*.yaml = 19 files (-- listing; includes S-024-partial-stdin.yaml); catalog/profiles = 9 yaml across 7 classes (README:48 claim "9 shipped across 7 classes" matches).

## 4. Reader-corpus sweeps (all clean — recorded as exercised coverage)

- env-key corpus census (LC_ALL=C, git grep over README.md CONTRIBUTING.md SECURITY.md docs/*.md docs/reference/*.md docs/prd/*.md skills/mischief-usage/SKILL.md): all keys >=1 hit EXCEPT MISCHIEF_QA_PORT (0 hits) → DOC-049.
- doc_link_census (skill script, root=/home/kara/mischief): 65 md files scanned, dead relative links: 0.
- doc_anchor_census: 30 md files scanned, dead internal anchors: 0.
- close-out residue census (STATUS:/TIER:/EVIDENCE:/RESIDUAL: over reader corpus): only docs/traceability-doctrine.md's own prohibition sentence names the tokens. No residue.
- counts: FAULT-CATALOG.md table census grep -cE '^\| *[PCISRFNT]-[0-9]{3}' = 113 rows; per-layer P14 S14 R12 F16 N18 C12 I14 T4 + 9 sim rows in layer I (ids counted with the sim doubles) — README.md:43 "104 primitives … 9 simulated cases … 113 rows total" verified exactly.
- release state: v0.1.0 tag exists (git tag); only v0.1.0 published. docs/RELEASE.md §v0.2.0 toolchain blocker is consistent with go.mod toolchain go1.26.11. README install steps anchor the published v0.1.0 assets; `curl -sI` on the release asset + checksums.txt URLs returns HTTP/2 302 (GitHub download redirect; asset exists). No release-claim rot filed.
- CONTRIBUTING.md CI description matches .github/workflows/ci.yml step list (build/vet/docs twins/cli-table/test/selftest/battery/shim/shim-drift/row-drift/registry-drift/verdict-export gates).

## 5. Findings — probes as they ran

### F1 (DOC-047) shipped-id count stale in skills/mischief-usage/SKILL.md:243
```
$ ls catalog/faults/*.yaml | wc -l
19
$ bin/mischief chaos matrix -markdown -project mischief 2>/dev/null | grep -oE '[A-Z]-[0-9]{3}' | sort -u | wc -l
19
$ bin/mischief chaos matrix -markdown -project mischief 2>/dev/null | grep -oE '[A-Z]-[0-9]{3}' | sort -u | tr '\n' ' '
C-009 F-008 F-009 I-002 N-001 N-012 P-001 P-020 R-001 S-001 S-004 S-010 S-011 S-020 S-021 S-022 S-023 S-024 T-001
rc=0
$ grep -n "18 ids\|18 shipped" skills/mischief-usage/SKILL.md
243:  per-run request log). The shipped loader serves exactly the 18 ids in
247:  layer primitives + the 9-row sim table, and 18 shipped ids =
```
SKILL.md:243 is a present-tense inventory claim; the shipped boundary now includes S-024-partial-stdin.yaml (catalog/profiles-era errno-handling wiring, PROF-021 commits 1c0a39a..8a75f37, 2026-12-05 window), after the 2026-11-20 count verification that the SKILL.md recompute sentence anchors. Tier: T3 (shipped binary enumerated the loaded catalog live).

### F2 (DOC-048) scratch-base contract omits GOTMPDIR
```
$ grep -n 'scratch base' README.md catalog/profiles/README.md | grep -i tmpdir
README.md:48: ... a `scratch:` selector names an absolute path under the scratch base (`$TMPDIR` or `/tmp`) ...
catalog/profiles/README.md:62: | `scratch-target` | the target is an absolute path under the scratch base (`$TMPDIR` or `/tmp`) ...
$ sed -n '421,437p' cmd/mischief/profile.go   # errnoTargetBase
  bases := []string{os.TempDir(), os.Getenv("GOTMPDIR"), "/tmp"}
$ sed -n '554,559p' internal/profile/executor.go   # underScratchBase docstring
  ... os.TempDir(), GOTMPDIR and /tmp are accepted: ... the go tool redirects the test
  process's TMPDIR to GOTMPDIR when it is set
$ git log --oneline -- internal/profile cmd/mischief/profile.go | grep -i gotmp
8a75f37 msf-prof-021: admit GOTMPDIR in the scratch rail — go test redirects TMPDIR to GOTMPDIR, so judge-env scratch targets were refused
```
Both reader pages still say "`$TMPDIR` or `/tmp`"; the rail accepts os.TempDir() (= `$TMPDIR` else `/tmp`), GOTMPDIR, and /tmp since PROF-021 landed. The runtime refusal Detail (internal/profile/executor.go:517 and :534: `outside the scratch base (%s, /tmp)` with os.TempDir()) likewise omits GOTMPDIR — that is a runtime-message instance of the same omission, named here for the closing worker's scope note; the primary fix is the two reader pages. Tier: T2 (source/docs differential; no live landing attempted — sanction-gated by design).

### F3 (DOC-049) MISCHIEF_QA_PORT documented nowhere reader-facing
```
$ git grep -l -F "MISCHIEF_QA_PORT" -- README.md CONTRIBUTING.md SECURITY.md 'docs/*.md' 'docs/reference/*.md' 'docs/prd/*.md' 'skills/mischief-usage/SKILL.md'
(no output — 0 hits)
$ git grep -n "MISCHIEF_QA_PORT" -- scripts docs '*.go' | grep -v _test
scripts/bunker-qa-mischief.sh:77/92: "MISCHIEF_QA_PORT pins one explicitly." / allocation fallback 7670..7699, export, MISCHIEFD_METRICS_ADDR/BUNKER_QA_UI_PORTS derive from it
docs/reference/operator.md:363: "Who sets it: scripts/bunker-qa-mischief.sh — it exports both plus MISCHIEFD_METRICS_ADDR and BUNKER_QA_UI_PORTS before it execs the harness"
```
operator.md's QA battery section documents the same contract's other two MISCHIEF_QA_* knobs but not MISCHIEF_QA_PORT (caller-settable to pin the probe port; default free-port scan 7670-7699; BUNKER_QA_UI_PORTS and MISCHIEFD_METRICS_ADDR derive from it). Its scope sentence covers only variables "the shipped binary reads", so this is a section-completeness gap, not a false-universal instance. Tier: T2 (corpus absence census with control arms: sibling MISCHIEF_QA_SERVE/RUN_DIR return operator.md hits).

## 6. Live boundary probe (T4) — documented serve/metrics contract, exercised exactly

```
$ MISCHIEFD_METRICS_ADDR=127.0.0.1:38441 bin/mischief serve --dir <stand-in>/serve-run   (backgrounded; stderr captured: empty — no bind failure)
$ curl -s -o /tmp/mx2.out -w "metrics:%{http_code}:%{content_type}\n" http://127.0.0.1:38441/metrics
metrics:200:text/plain; version=0.0.4; charset=utf-8
$ curl -s -o /tmp/rx2.out -w "root:%{http_code}:%{content_type}\n" http://127.0.0.1:38441/
root:404:text/plain; charset=utf-8
$ grep -c "mischiefd_" /tmp/mx2.out
39
$ grep "^mischiefd_" /tmp/mx2.out     (families: up, start_time_seconds, cycles_total, scrapes_total, revert_total{result=...}, errors_total{reason=...}, revert_duration_seconds_{bucket,sum,count})
$ ls serve-run/: boot.json health.json mischiefd.lock reverter.jsonl
$ kill <daemon pid> ; ss -ltn | grep -c 38441 -> 0
```
The documented contract (OPERATIONS.md: /metrics 200 text/plain version=0.0.4, "/" 404, health.json written atomically, no health HTTP surface) is served exactly as written. No finding.

### Probe confound disclosure (first attempt, self-corrected)
The first serve probe used port 19464, which is already owned by an unrelated hosted metrics service on this host (its response carried python_gc_/dexdat_ families). The daemon's documented non-fatal bind refusal left the daemon running with no HTTP surface, and the curl hit the foreign service. Recorded here so the confounded outputs are never read as evidence; the finding-capable sweep above used a kernel-assigned free port (38441) instead. Also on record: a later `pkill -f "mischief serve ..."` chain matched its own invoking shell (pattern appears in the wrapper cmdline) and truncated the trailing commands — re-done with bracket-pattern pgrep and explicit pid; no self-termination of any hermes process occurred.

## 7. Coverage left unverified this tick

- `selftest --all` / battery cells live re-verification (LANES.md:88 "21 cells, 13 land+revert"): refuses on this host by design (`rails: host_not_sanctioned ... rc=2, nothing written`); sanction is owner-gated so the cell count was not re-derived. CI is the authority for that count.
- docs/dogfood, docs/verification, docs/chaos dated history trees: excluded corpus (dated records), not audited.
- profile run / arm landing behaviors, install/uninstall round trips: not exercised (fault-landing verbs are sanction-gated; landing on this shared host is out of scope).
- published-release binary behavior (v0.1.0 asset unpack + doctor): unverified this tick (README's v0.1.0-only claims remain tag-consistent as recorded in §4).
