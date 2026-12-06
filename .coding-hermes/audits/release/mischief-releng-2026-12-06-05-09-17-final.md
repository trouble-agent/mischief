# mischief releng — RELEASE-013 sweep pass (final, audit only)

- Tick: `RELEASE-013` (releng sweep pass 2026-12-06, measured 2026-12-06 ~05:09 -05)
- Product: `trouble-agent/mischief` (canonical `/home/kara/mischief`; audit worktree `/home/kara/worktrees/mischief-RELEASE-013`, branch `wt/RELEASE-013`, base `fb3683a`)
- Mode: **AUDIT ONLY** — no tag, no `gh release create`, no force-move, no version edit, no board/`waves/` edits.
- Baseline: `v0.1.0`; Proposed: `v0.2.0` (minor)

## Decision

**NO-CUT for v0.2.0 at candidate `fb3683a`.**

The board carries **no explicit owner-authorization row** for a v0.2.0 cut. Every
authorization-token hit in `tasks.jsonl` is a *refusal* record from an earlier
sweep (RELEASE-010 closed, RELEASE-011 closed, RELEASE-012 complete — all read
"no cut authorization"), and the rolling RELEASE-013 row (pass 5, pending,
updated 2026-12-06T05:26:16Z) states plainly: *"owner cut authorization still
not granted"*. Scheduler text is not authorization; none was invented here.
All mechanical gates that were checked are green at the candidate except the
two candidate-binding evidence layers (GitReins, dogfood), which remain owed.

## Evidence

### 1. Candidate truth and remote parity

```
$ cd /home/kara/worktrees/mischief-RELEASE-013 && git fetch origin
$ git rev-parse origin/main
fb3683ad8fbf3c38c55c9dce11659596e2a76e27
$ git ls-remote origin main
fb3683ad8fbf3c38c55c9dce11659596e2a76e27	refs/heads/main
$ git tag -l 'v*'
v0.1.0
```

Candidate = **`fb3683ad8fbf3c38c55c9dce11659596e2a76e27`** (short `fb3683a`,
commit date 2026-12-05 12:52:30 -0500, subject "board: file SANCTION-001 —
stale empty marker-shaped residue in $HOME + doctor re-detect guard").
Local `origin/main` ref == `git ls-remote` answer — **parity confirmed**.
The audit worktree HEAD is exactly the candidate; tree clean (0 modified
paths) before and after all probes.

Baseline tag identity: `v0.1.0` = annotated tag object `af9a38fd51df655ac6c4a77664e3b835e31cb3d4`
peeling to commit `b123b4e6dd2541b5b4d1ce89af42ef8922bae2bb` (2026-10-07 11:28:54 -0500).

### 2. Census `v0.1.0..origin/main`

```
$ git rev-list --count v0.1.0..origin/main
891
$ git rev-list --count --merges v0.1.0..origin/main
137
$ git rev-list --count --no-merges v0.1.0..origin/main
754
$ git log --no-merges --format=%s v0.1.0..origin/main | grep -c '^feat'
1
$ git log --no-merges --format=%s v0.1.0..origin/main | grep -c '^fix'
26
$ git log --no-merges --format=%s v0.1.0..origin/main | grep -c '^perf'
0
$ git log --no-merges --format=%s v0.1.0..origin/main | grep -c '!$'
0
$ git log --no-merges --format=%B v0.1.0..origin/main | grep -c '^BREAKING CHANGE'
0
$ git log --no-merges --format=%s v0.1.0..origin/main | grep '^feat'
feat(daemon): serve Prometheus metrics on a separately bound listener (MISCHIEF-OPS-001)
```

(grep `-c` exits 1 on the zero counts — no-match, expected.)

| Bucket | Count |
|---|---:|
| Total commits | 891 |
| Merge commits | 137 |
| Non-merge commits | 754 |
| `feat` | 1 |
| `fix` | 26 |
| `perf` | 0 |
| Typed-bang subjects (`!`-terminated) | 0 |
| Line-start `BREAKING CHANGE` footers | 0 |

Semver read: 1 feat + 26 fix + 0 breaking → **minor bump → v0.2.0** (consistent
with the standing proposal). Note the `fix` census grew 25→26 vs pass 6 because
`fix(release): bump Go toolchain to 1.26.11 for v0.2.0` (`c952911`, 2026-12-05)
landed after that pass — see Known issues #7.

### 3a. Tag collision gate

```
$ git ls-remote --tags origin refs/tags/v0.2.0
(empty — exit 0)
$ git ls-remote --tags origin
af9a38fd51df655ac6c4a77664e3b835e31cb3d4	refs/tags/v0.1.0
b123b4e6dd2541b5b4d1ce89af42ef8922bae2bb	refs/tags/v0.1.0^{}
$ gh release list --repo trouble-agent/mischief --limit 5
v0.1.0	Latest	v0.1.0	2026-10-07T16:35:57Z
```

**MET** — no `v0.2.0` tag exists locally or remotely; the only forge Release is
published `v0.1.0`.

### 3b. Exact-tip hosted CI

```
$ gh run list --repo trouble-agent/mischief --limit 5 \
    --json status,conclusion,displayTitle,headBranch,createdAt,headSha,databaseId
[{"conclusion":"success","createdAt":"2026-12-05T17:52:40Z","databaseId":47550374898,
  "displayTitle":"board: file SANCTION-001 — stale empty marker-shaped residue in $HOME…",
  "headBranch":"main","headSha":"fb3683ad8fbf3c38c55c9dce11659596e2a76e27","status":"completed"},
 {"conclusion":"success", ... run 47535139475 @ 06f1b45 ...},
 {"conclusion":"success", ... run 47534994115 @ 2ba4417 ...},
 {"conclusion":"success", ... run 47534744635 @ ac1dc80 ...},
 {"conclusion":"success", ... run 47534471239 @ bc0ca20 ...}]
$ gh run view 47550374898 --repo trouble-agent/mischief --json jobs --jq '.jobs[] | .name + ": " + .conclusion'
Build & Test (1.24): success
$ gh run view 47550374898 --repo trouble-agent/mischief --json headSha,status,conclusion,url
{"conclusion":"success","headSha":"fb3683ad8fbf3c38c55c9dce11659596e2a76e27",
 "status":"completed","url":"https://github.com/trouble-agent/mischief/actions/runs/47550374898"}
```

**MET** — run id **`47550374898`**, `completed`/`success`, headSha exactly the
candidate, sole job `Build & Test (1.24)` successful. All 5 newest main runs
are green.

### 3c. Local gates (audit worktree at candidate)

```
$ go build ./...
(no output, exit 0)
$ go vet ./...
(no output, exit 0)
$ go test -count=1 ./...
ok  github.com/trouble-agent/mischief/cmd/mischief            13.950s
ok  github.com/trouble-agent/mischief/internal/backend_docker 16.875s
ok  github.com/trouble-agent/mischief/internal/backend_net     0.121s
ok  github.com/trouble-agent/mischief/internal/backend_resource 0.324s
ok  github.com/trouble-agent/mischief/internal/backend_signal  0.562s
ok  github.com/trouble-agent/mischief/internal/backend_sim     1.660s
ok  github.com/trouble-agent/mischief/internal/battery         0.120s
ok  github.com/trouble-agent/mischief/internal/catalog         0.147s
ok  github.com/trouble-agent/mischief/internal/chaos           0.137s
ok  github.com/trouble-agent/mischief/internal/cloudallow      0.123s
ok  github.com/trouble-agent/mischief/internal/daemon         47.348s
ok  github.com/trouble-agent/mischief/internal/doctor          0.130s
ok  github.com/trouble-agent/mischief/internal/journal         0.133s
ok  github.com/trouble-agent/mischief/internal/observe         0.121s
ok  github.com/trouble-agent/mischief/internal/ops             0.021s
ok  github.com/trouble-agent/mischief/internal/plan            0.007s
ok  github.com/trouble-agent/mischief/internal/plane           0.002s
ok  github.com/trouble-agent/mischief/internal/profile         1.244s
ok  github.com/trouble-agent/mischief/internal/profile/findingschema 0.004s
ok  github.com/trouble-agent/mischief/internal/rails           0.003s
ok  github.com/trouble-agent/mischief/internal/reverter       22.081s
ok  github.com/trouble-agent/mischief/internal/sanction        0.004s
ok  github.com/trouble-agent/mischief/internal/selftest        4.087s
ok  github.com/trouble-agent/mischief/internal/verdict         0.012s
(exit 0 — 24/24 packages ok)
$ make release-dry
goreleaser check
  • checking                                  path=.goreleaser.yml
  • 1 configuration file(s) validated
  • thanks for using GoReleaser!
(exit 0)
$ go version
go version go1.26.11 linux/amd64
```

**ALL MET** — build, vet, full fresh suite, and release-dry green at the exact
candidate. Local toolchain go1.26.11 matches `go.mod` (`go 1.24` /
`toolchain go1.26.11`), i.e. the RELEASE-018 fix is live in this tree.

### 3d. QA-MISCHIEF-002-R2

```
$ jq -sr 'map(select(.id=="QA-MISCHIEF-002-R2")) | last | {id, status, commit_hash}' \
    /home/kara/mischief/.coding-hermes/board/tasks.jsonl
{
  "id": "QA-MISCHIEF-002-R2",
  "status": "complete",
  "commit_hash": "360f044034ab01b6c2a5d9a2b5c0ddfd927a933f"
}
$ git merge-base --is-ancestor 360f044034ab01b6c2a5d9a2b5c0ddfd927a933f origin/main && echo "ANCESTOR rc=0"
ANCESTOR rc=0
```

Row status **complete** (updated 2026-11-30T18:23:31Z). Fresh JIT-agent battery
evidence **exists**: the 2026-11-30 wave (leg A of
`mischief-foreman-2026-11-30-07-46-22`) ran the JIT battery **PASS** on
bunker-drs-01 agent `7d12b291` at fix-bearing head `6559c38` **with pre-destroy
probes captured** (mode=systemd-run, arm pid 935661 vs revert pid 935668,
ActiveState=inactive, ExecMainStatus=0) — exactly what this row's AC(1)
demanded after three prior agent-side reds. Merged as `94c55b1`; GitReins judge
**PASS/COMPLETE run `db1a6a70` at graded tip `2f36bfe`**; the close-order
re-grade at `360f044` is PASS but `pass_class=degraded` (second-pass reviewer
absent) — the clean judged PASS remains `db1a6a70` at `2f36bfe`.

Honest binding check: `git merge-base --is-ancestor 6559c38 origin/main` →
rc=0 (fix-bearing battery head is an ancestor of the candidate), so the
evidence is **bound-via-ancestor, not candidate-bound** — no JIT battery has
run at the exact candidate sha. A newer battery exists
(`/home/kara/.hermes/qa/evidence/mischief/mischief-qa-2026-12-05-00-47-19/`,
agent `387ca16f` @ dedi-2, head `d6b1831`, 26 evidence rows, launched
2026-12-05T01:06:19Z) but it owned QA-MISCHIEF-011, not 002-R2; its head is
likewise an ancestor of the candidate (rc=0).

### 3e. Candidate-bound GitReins

```
$ git ls-files | grep -i gitreins
.coding-hermes/audits/ops/gitreins-registry-reconcile-2026-12-02.md
$ ls /home/kara/mischief/.gitreins/history/ | sort | tail -5
2026-12-01
2026-12-02
2026-12-03
2026-12-05
mischief-pm-2026-11-18-23-37-05
$ jq -r '[input_filename, .task_id, .commit, .passed] | @tsv' <verdict.json in 2026-12-03/05 dirs>
/home/kara/mischief/.gitreins/history/2026-12-03/f0ba5801/verdict.json  MISCHIEF-OPS-003   673de79e… true
/home/kara/mischief/.gitreins/history/2026-12-03/0c5cfb89/verdict.json  QA-MISCHIEF-008-R1 86030192… true
/home/kara/mischief/.gitreins/history/2026-12-03/4d3cf8e2/verdict.json  README-14          86030192… true
/home/kara/mischief/.gitreins/history/2026-12-03/c7d9e40d/verdict.json  QA-MISCHIEF-008    de502ee2… false
/home/kara/mischief/.gitreins/history/2026-12-03/fe75fb20/verdict.json  MISCHIEF-OPS-003   20d343a1… true
/home/kara/mischief/.gitreins/history/2026-12-03/e74d16c4/verdict.json  QA-MISCHIEF-008    de502ee2… true
/home/kara/mischief/.gitreins/history/2026-12-03/ced3a8e4/verdict.json  QA-MISCHIEF-008-R1 86030192… true
/home/kara/mischief/.gitreins/history/2026-12-03/9b52aba5/verdict.json  README-14          86030192… true
/home/kara/mischief/.gitreins/history/2026-12-05/955e1021/verdict.json  QA-MISCHIEF-011    2ba4417e… true
/home/kara/mischief/.gitreins/history/2026-12-05/fc9983d3/verdict.json  DOC-046            bc0ca20a… true
/home/kara/mischief/.gitreins/history/2026-12-05/f59b4ddc/verdict.json  QA-MISCHIEF-011    ac1dc808… true
/home/kara/mischief/.gitreins/history/2026-12-05/40f236a3/verdict.json  DOC-046            ac1dc808… true
$ grep -rl "fb3683ad8fbf3c38c55c9dce11659596e2a76e27\|fb3683a" /home/kara/mischief/.gitreins/history/
(no matches)
$ git merge-base --is-ancestor 2ba4417e3a65c86666c9c064597aa63d5262acd8 origin/main && echo "ANCESTOR rc=0"
ANCESTOR rc=0
```

The tree tracks **no `.gitreins` config** (the only `gitreins` match in
`git ls-files` is an audit doc); verdict history lives untracked in the
canonical checkout. Newest verdicts (2026-12-05, all `passed: true`) grade
ancestor tips `2ba4417`/`ac1dc80`/`bc0ca20`. **No verdict is bound to the
candidate `fb3683a`.** → Gate **OWED** (same posture as pass 6).

### 3f. Dogfood posture

```
$ tail -30 /home/kara/mischief/.coding-hermes/dogfood-log.md   (excerpt)
2026-11-29 03:22 -05 (08:22 UTC) — delivery 11: records-only provenance close; product unchanged since delivery 10
- TARGET: canonical /home/kara/mischief ... HEAD e1234f6…→ … git diff --name-only 353962f..origin/main is empty (0 files) …
- VERDICT: PROMISING-BUT-ROUGH, unchanged. … pending honesty/documentation edges stay MISCHIEF-DF-078, MISCHIEF-DF-079, MISCHIEF-DF-080.
$ git merge-base --is-ancestor 353962f origin/main && echo "ANCESTOR rc=0"
ANCESTOR rc=0
```

Newest dogfood evidence is **delivery 11, 2026-11-29 03:22 -05** at then-HEAD
`353962f`, verdict PROMISING-BUT-ROUGH. `353962f` is an ancestor of the
candidate → dogfood evidence is **bound-via-ancestor only**; the product has
moved since (pass 6 measured 32 product paths since the last dogfood-bound
tree, and the candidate is a further 14 commits past pass 6's candidate).
Pass 5's rolling row already recorded "dogfood refresh owed" — still owed.
→ Gate **OWED**.

### Delta vs previous sweep (pass 6, 2026-12-05T04:27, candidate `06d8faf`)

```
$ git rev-list --count 06d8faf1fd3ccccbea3a90019dd41919ff28b0d2..origin/main
14
$ git diff --name-only 06d8faf1fd3ccccbea3a90019dd41919ff28b0d2..origin/main | grep -v '^\.coding-hermes/'
docs/RELEASE.md
docs/prd/mischief-v0.1.html
docs/prd/mischief-v0.1.md
go.mod
internal/backend_net/proxy_test.go
tools/gen-docs.py
tools/gen-docs_test.py
```

- **RELEASE-018 (P1 toolchain security): RESOLVED.** `fix(release): bump Go
  toolchain to 1.26.11 for v0.2.0` (`c952911`, 2026-12-05) landed; RELEASE-018
  closed 2026-12-05T06:21:54Z (close run `47488581892`); `go.mod` now pins
  `toolchain go1.26.11` and the local suite ran on go1.26.11.
- **QA-MISCHIEF-011 and DOC-046 (P3 note material): complete** (closed
  2026-12-05T15:14Z / 15:13Z). MISCHIEF-DF-078/079/080 also complete.

### Authorization census (the decision gate)

```
$ grep -ic "owner.authoriz|owner-authorized|authorized by owner|release authorized" tasks.jsonl
3
$ jq -sr 'map(select(.id=="RELEASE-010" or .id=="RELEASE-011" or .id=="RELEASE-012")) | .[] | {id, status, title}'
RELEASE-010 closed  "…NO-GO — no cut authorization + live P1 MISCHIEF-DF-30…"
RELEASE-011 closed  "…v0.2.0 remains NO-GO — no cut authorization + unresolved P1 clean-machine QA recurrence"
RELEASE-012 complete "Release gate: trouble-agent/mischief v0.2.0 is NO-GO — three current clean-machine P1 recurrences…"
$ jq -sr 'map(select(.id=="RELEASE-013")) | last | {id, status, title}'
RELEASE-013 pending "Release-readiness sweep 2026-12-01 (pass 5): … owner cut authorization still not granted; dogfood refresh owed"
```

All three token hits are *demands for* authorization, not grants. No row
records an owner decision naming v0.2.0 + a candidate sha. **Authorization:
ABSENT.**

## Known issues

1. **Owner cut authorization absent** (primary blocker). Propose ≠ permission;
   default NO-CUT holds.
2. **No candidate-bound GitReins verdict.** Newest PASS verdicts bind ancestor
   tips (2ba4417 et al.); nothing grades `fb3683a`. `.gitreins` is untracked in
   the repo, so all GitReins evidence is host-local.
3. **Dogfood evidence ancestor-bound only** (delivery 11 @ `353962f`,
   2026-11-29); product moved since; refresh owed.
4. **QA-MISCHIEF-002-R2 battery is ancestor-bound** (`6559c38`) and the final
   close-order re-grade at `360f044` is `pass_class=degraded` (no second-pass
   reviewer). Clean judge PASS `db1a6a70` @ `2f36bfe` stands; no battery at the
   exact candidate.
5. **Open non-gating rows** (note material, not cut gates): QA-MISCHIEF-008
   (review), MISCHIEF-DF-76-R1 (pending), QA-MISCHIEF-CHAOS-4 (blocked).
6. **Published v0.1.0 asset remains stale/vulnerable** (built go1.24.13; pass 6
   binary scan: 43 stdlib vulnerabilities) — deployment-side exposure until the
   v0.2.0 cut ships a rebuilt artifact.
7. **Partial v0.2.0 prep already on main**: the toolchain bump commit is
   subject-tagged "for v0.2.0" but no version surface has been flipped and no
   tag exists — prep is evidence, not a cut.

## Unblock

1. **Owner authorization** — an explicit owner decision naming the version
   (v0.2.0) and the candidate sha (then-current `origin/main` tip), recorded by
   the owner on the board. This is the sole hard gate this sweep adds nothing
   to.
2. On authorization: **candidate-bound dogfood refresh** (re-walk sanctioned
   workflow at the current tip) and a **GitReins verdict grading the candidate**
   (or a descendant tip at cut time).
3. Then follow the repo release flow (`docs/RELEASE.md`): version prep →
   annotated tag → tag-triggered `release.yml` (build/vet/test, selftest, live
   battery cell, shim proofs, goreleaser) → draft Release → verify assets,
   checksums, and `go version -m` stamps (must show go1.26.11, `vcs.modified=false`).
4. Note-material for release notes: QA-MISCHIEF-008, MISCHIEF-DF-76-R1,
   QA-MISCHIEF-CHAOS-4 (and the 2026-10→2026-11 JIT-agent reverter saga,
   closed by QA-MISCHIEF-002-R2).

## No-mutation boundary

No tag was created or moved; no Release object was created or edited; no asset
was uploaded; no version file was edited; no `gh release create` was run; no
board or `waves/` file was touched; the only commit in this pass is this audit
file on `wt/RELEASE-013`.
