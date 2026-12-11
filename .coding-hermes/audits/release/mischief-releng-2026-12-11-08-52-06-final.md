# mischief — release readiness sweep 2026-12-11 (tick mischief-releng-2026-12-11-08-52-06)

Measured by tick `mischief-releng-2026-12-11-08-52-06` at 2026-12-11T08:59Z.
Target: `trouble-agent/mischief` (release remote `origin git@github.com:trouble-agent/mischief.git`), default branch `main`.
Lane posture: verify-only. Nothing was tagged, published, version-bumped, or deployed by this pass.

## Decision

**NO-CUT, propose v0.2.0 (minor).**

Three independent gate families hold the cut, in the order the repository's own release
driver reaches them:

1. **Toolchain security gate now RED** (new this pass, RELEASE-019). `go.mod` pins
   `toolchain go1.26.11`, and a `govulncheck` run under that exact toolchain exits **3**
   with three *reachable* standard-library advisories, all fixed in **go1.26.12**.
   RELEASE-018's remedy (1.26.11) is therefore insufficient against today's advisory DB.
2. **Clean-machine QA P1 open** (QA-MISCHIEF-002-R4 in progress / R3 blocked): the
   R4 fix is merged, but the mandatory 3x clean-machine battery on the candidate has not
   been run, so the TTL-revert-after-kill-9 behaviour is unverified on a fresh host.
3. **Owner cut authorization not granted** — no owner statement naming v0.2.0 and a
   baseline exists on the board, in events, or in release memory.

Secondary (not cut-blocking on their own, but they keep the notes' `## Known issues`
section non-empty): candidate-bound dogfood refresh is blocked by the auto-disabled
dogfood lane, and candidate-bound GitReins is structurally absent.

## Anchors

| field | value |
|---|---|
| tip (authority) | `086de249cb114f5f5620e8f8ebc122666035190f` |
| tip tree | `75d5e963e5534d682dcead2e24105d4e2ac2b4e2` |
| fetched via | `git -C /home/kara/mischief fetch --no-tags origin main` → exit 0 |
| local checkout | `/home/kara/mischief`, 0 ahead / 1 behind origin/main (not fast-forwarded: verify-only) |
| prior certified candidate | `f0136d70ab01d8b48b98a8ccf7e8f42588ab5f4d` (RELEASE-013, 2026-12-07) |
| prior prior candidate | `fb3683ad8fbf3c38c55c9dce11659596e2a76e27` |
| product delta prior-candidate → tip | 20 paths, excluding `.coding-hermes/` and `.gitreins/` |
| census endpoint | tip `086de24` (v0.1.0 tag peel `b123b4e` .. tip) |
| release artifact (this file) | `.coding-hermes/audits/release/mischief-releng-2026-12-11-08-52-06-final.md` |

The 20 product paths changed since `f0136d7`:

```
.github/workflows/ci.yml            Makefile
README.md                           catalog/profiles/README.md
docs/CATALOG.md                     docs/EXPERIMENTS.html
docs/EXPERIMENTS.md                 docs/OPERATIONS.md
docs/RELEASE.md                     docs/dogfood/2026-12-07-profiles-corpus-refresh.md
docs/reference/operator.md          internal/catalog/README.md
internal/reverter/lifecycle_test.go internal/reverter/owner.go
internal/reverter/owner_spawn_test.go
scripts/qa-ui-probe.sh              skills/mischief-usage/SKILL.md
tools/check_verdict_exports.py      tools/check_verdict_exports_test.py
tools/export-gitreins-verdict.sh
```

`internal/reverter/owner.go` is the only shipped-binary path in that set that carries
behaviour: commit `44b09d8` ("confirm owner liveness before accepting systemd-run",
QA-MISCHIEF-002-R4). Confirmed merged into `origin/main`.

## Release surface

Repository-owned tooling (no external release script; the tag IS the publication action):

| element | path | state |
|---|---|---|
| tag-triggered publisher | `.github/workflows/release.yml` | present, `on: push` `v*` tags |
| packaging | `.goreleaser.yml` | `goreleaser check` exit 0 at tip |
| flow doc | `docs/RELEASE.md` | present; tag push → gates rerun → DRAFT Release |
| make targets | `Makefile` | `bin build vet test shim dist release-dry tags vulncheck docs-check row-drift registry-drift toolchain-check artifact-check` |
| version surface | none in tree (tag-stamped via `-X main.gitSha`) | tag-driven, no version file to bump |

Because the release workflow triggers on the tag push and opens a DRAFT Release, a cut
must not be done with a manually created Release object — that would bypass goreleaser
and the draft-review step. The cut is a tag push, per `docs/RELEASE.md`.

Tags: remote `refs/tags/v0.1.0` = `af9a38fd51df655ac6c4a77664e3b835e31cb3d4` (annotated),
peels to `b123b4e6dd2541b5b4d1ce89af42ef8922bae2bb`; local tag is the same annotated
object peeling to the same commit — no local/remote divergence. No `v0.2.0` tag exists,
so no tag collision and nothing to force-move.

Published release (re-read live this pass):

| field | value |
|---|---|
| tag | v0.1.0 |
| publishedAt | 2026-10-07T16:35:57Z |
| isDraft / isPrerelease | false / false |
| assets | `checksums.txt` (202 B), `mischief_v0.1.0_linux_amd64.tar.gz` (3352372 B), `mischief_v0.1.0_linux_arm64.tar.gz` (3071951 B) |

Checksum verification (re-measured this pass, not carried): `checksums.txt` as published
names `f07e790582e7d9fc8abaed3d9ffecf868439580a5d1c86ac60e184143b801a32` for the amd64
archive and `5f2db140db1d6afbe23ea612d1a6c978df1e58efc77282f40c7cc381e81eb16e` for arm64;
both match the forge-reported per-asset digests exactly.

## Census (v0.1.0 → tip)

`coding-hermes-releng/scripts/conventional-commit-census.py /home/kara/mischief b123b4e 086de24`

| bucket | count |
|---|---|
| non-merge total | 864 |
| feat | 2 |
| fix | 26 |
| chore | 39 |
| ci | 1 |
| docs | 56 |
| test | 4 |
| other conventional (board 301, dogfood 85, foreman 54, qa 35, releng 28, ops 23, pm 10, wave 9) | 570 |
| non-conventional subjects | 166 |
| recognized conventional (subtotal) | 128 |
| breaking subjects (`type!:`) | 0 |
| breaking footers (`BREAKING CHANGE:`) | 0 |

Sum check: 864 = 864. Helper `bump_rule=minor`, which here agrees with a real product
content check rather than being a mechanical default: the two `feat` commits are

- `0b52fb8` feat(daemon): Prometheus metrics on a separately bound listener (MISCHIEF-OPS-001) — already inside the prior candidate;
- `8e07753` feat(ops): track redacted GitReins verdict exports (MISCHIEF-OPS-006) — landed 2026-12-07T16:56Z, i.e. **after** the prior candidate.

No breaking marker anywhere in the range, so no major bump is implied and no major-release
confirmation is owed. Proposed version: **v0.2.0**.

## CI truth at the exact tip

| run id | head sha | status | conclusion | job | steps |
|---|---|---|---|---|---|
| 48732324486 | `086de249cb114f5f5620e8f8ebc122666035190f` | completed | success | Build & Test (1.24) | 20 |

Window: `gh run list --repo trouble-agent/mischief --limit 20` is 20/20 completed
success (newest 48732324486 at 2026-12-11T06:57Z, oldest in window 48589897724 at
2026-12-10T16:12Z). No red, cancelled, or skipped run in the window.

Release-process change inside the delta, inspected rather than assumed equivalent: the
tip's `ci.yml` adds three steps — a PyYAML install for the registry drift gate, the
`tools/check_verdict_exports.py` gate, and `tools/check_verdict_exports_test.py`. All
three execute in the green tip run, so the added gates are wired and green, not merely
present in the file.

## Local gates (isolated detached worktree at the tip)

Worktree `/home/kara/.hermes/cache/scratch/mischief-releng-wt-20261211`, HEAD `086de24`,
`TMPDIR`/`GOTMPDIR` set to a real (non-symlink) directory under the NVMe scratch tree,
`/tmp/catalog` confirmed absent — the two host traps recorded in RELEASE-014 and
RELEASE-016 were both avoided deliberately.

| gate | command shape | exit | evidence |
|---|---|---|---|
| build | `go build ./...` | 0 | no output |
| vet | `go vet ./...` | 0 | no output |
| tests | `go test -count=1 ./...` | 0 | 24 `ok` packages, zero FAIL, zero `---` failure lines |
| goreleaser config | `goreleaser check` | 0 | 1 configuration file validated |
| TTL-revert target test | `go test -count=3 -run TestOwnerSurvivesKill9AndRevertsAtTTL ./internal/reverter/` | 0 | 3/3 PASS |
| vulnerability scan (pinned toolchain) | `govulncheck ./...` under `GOTOOLCHAIN=go1.26.11` | **3** | 3 reachable stdlib vulns — see RELEASE-019 |
| vulnerability scan (remedy proof) | `govulncheck ./...` under `GOTOOLCHAIN=go1.26.12` | **0** | 0 reachable; 2 module-level unreached |

Docker is present on the host (server 29.1.3), so the docker-graded selftest cells grade
pass-or-skip rather than a setup failure. The live `selftest --all`, `battery` and
cross-arch `shim-build --smoke` steps that CI runs were **not** re-executed locally by
this pass: they are CI's receipt in run 48732324486 at this exact SHA, and running them
here would mutate host state (fault landing) that a verify-only lane must not touch.
Local coverage is therefore build/vet/unit-test/goreleaser/vulncheck — named, not implied.

## Version hygiene

- `go.mod`: `go 1.24`, `toolchain go1.26.11` — pin present and honoured by CI.
- No VERSION file, no in-tree version literal to bump; `mischief version` prints the
  tag for a real goreleaser release and `0.0.0-SNAPSHOT-<shortsha>` for a dry run.
- `docs/RELEASE.md` states archives MUST be built with "Go 1.26.11 or newer" and lists
  the two RELEASE-018 advisories. That statement is now stale in content (a third
  advisory family is reachable at 1.26.11); see RELEASE-019.
- `make vulncheck` exists (DOC-053 fix landed) and is documented as a manual, non-CI
  pre-publication check. It is not enforced by the release workflow.

## New blocker — RELEASE-019 (P1)

`GOTOOLCHAIN=go1.26.11 govulncheck ./...` at the tip exits **3**:

| advisory | package | found in | fixed in |
|---|---|---|---|
| GO-2026-7052 | net/http (stdlib) | go1.26.11 | go1.26.12 |
| GO-2026-7051 | net/http (stdlib) | go1.26.11 | go1.26.12 |
| GO-2026-7049 | net/http (stdlib) | go1.26.11 | go1.26.12 |

Traces run through `internal/backend_sim/sim.go` (self-call via `http.Client.Do`) and
`internal/selftest/proxy.go` — i.e. code that is in the shipped binary, not test-only.
Red-proof at 1.26.11 and green-proof at 1.26.12 were both measured this pass on the same
tree, so the remedy is closed-form and needs no rediscovery: bump the `toolchain`
directive to `go1.26.12`, refresh the advisory paragraph in `docs/RELEASE.md`, and
`make vulncheck` should exit 0. The 1.26.12 toolchain is installable on this host (it
downloaded and ran during this probe).

## Open blocker census (board at the tip)

| row | pri | status | relevance to the cut |
|---|---|---|---|
| QA-MISCHIEF-002-R4 | P1 | in_progress | clean-machine 3x TTL-revert battery unverified at the tip; fix `44b09d8` merged |
| QA-MISCHIEF-002-R3 | P1 | blocked | the recurrence record R4 answers; keep until R4 closes |
| RELEASE-019 | P1 | new | toolchain vuln gate red (this pass) |
| RELEASE-013 | P1 | pending | rolling readiness row (refreshed by this pass) |
| WAVE-JUDGE-CAP-1 | P2 | pending | tier-2 fix-verification caps docs rows at needs_review; blocks honest close of docs rows, not the binary |
| WAVE-SCRATCHLEAK-INV-1 | P3 | pending | inverse-direction scratch-leak red under load; CI green and the full local suite was green this pass |
| MISCHIEF-OPS-010 | P3 | pending | dogfood lane auto-disabled; re-arm gate fails on 24h lock-class errors |
| QA-MISCHIEF-013 | P3 | pending | upgrade cell FAIL is harness-generatory (v0.1.0 predates install-check.sh) |
| MISCHIEF-OPS-011 | P3 | pending | PM lane committed to the shared checkout without fetching (ahead 1 / behind 1) |
| QA-MISCHIEF-CHAOS-4 | P3 | blocked | phantom scheduler target path |
| README-16/17/18/19 | P4/P5 | pending | doc polish only |
| RELEASE-013-DOGFOOD-R1 | P3 | pending | sanctioned profile-run observation on the bunker plane |

## Dogfood binding

Newest in-tree dogfood record: `docs/dogfood/2026-12-07-profiles-corpus-refresh.md`,
base `04150be`, verdict "pass with named gaps". It explicitly leaves these unexercised:
`profile run` end-to-end (sanction gate), `arm`/`land`/`revert`/`selftest`/`battery`/`sim`,
the load-gate refusal path, `install` privileged postures, and `serve`/`plane`.

Binding status: **DEGRADED**. `04150be` is an ancestor of the tip, but 19 product paths
have changed since it (`git diff --name-only 04150be tip -- . ':!.coding-hermes'`),
including `internal/reverter/owner.go` — a shipped-behaviour path the record did not
exercise. No artifact binds a dogfood observation to `086de24`.

The refresh is *blocked*, not merely owed: `mischief-dogfood` is `enabled=0`
(`disabled_by=auto-disable`, reason "failure rate 90% (72/80)"), and MISCHIEF-OPS-010's
2026-12-10 measurement shows 31 database-lock-class errors in the trailing 24h, so its
re-arm gate fails. Nothing in this lane can close that.

## GitReins

At the tip, `git ls-tree -r --name-only origin/main | grep -c '^\.gitreins/'` = 0: the
candidate tree carries no GitReins configuration, so a candidate-bound verdict cannot
exist for it. Candidate-bound GitReins is **UNVERIFIED**, unchanged from prior passes.

Tracked verdict exports (MISCHIEF-OPS-006, landed this range) exist under
`.coding-hermes/audits/gitreins/`: `2026-11-30/38d548f2`, `2026-11-30/9a0c5f44`,
`2026-12-01/17acdc83`, `2026-12-07/d1da4915` (each with a `.sha256` sidecar). The newest,
`d1da4915`, grades `684ff04` — the prior pass's evidence commit, not this tip.
No verdict was run by this pass: judging the release bookkeeping row would produce a
task-scoped verdict, not a candidate-bound one, and it would not change this decision.

## Deployed-binary staleness

`/home/kara/.local/bin/mischief` is 7,962,808 bytes, mtime 2026-10-16, and self-reports
`mischief v0.1.0`. It is 864 non-merge commits behind the tip, so any CLI observation
made with it describes v0.1.0, not the candidate. No service unit consumes it (carried
from prior passes; no unit named mischief was found then and none is introduced here).
This is a standing operator staleness note, not a cut blocker.

## Lane hygiene observations (not product findings)

- **The 2026-12-10 releng tick left no durable trace.** Scheduler shows
  `mischief-releng` last tick completed 2026-12-10T04:03 local; there is no ledger key,
  no board carrier, and no commit for a 2026-12-10 releng tick. Either an idle/dry tick
  or a stranded pass — indistinguishable from the record, so it is reported rather than
  inferred.
- **Bookkeeping commits keep buying full CI runs.** This range contains repeated
  `board:`-only commits each triggering a ~45-minute CI cycle. The prior pass recommended
  gating future releng passes on the product-subtree hash; that recommendation remains
  unactioned and is a scheduler/foreman decision, not a worker task. No row filed: it
  duplicates that recommendation, and filing it again would dispatch work nobody owns.

## Material for the notes' `## Known issues` section (when a cut is authorized)

- Clean-machine TTL revert after CLI kill-9 remains unverified on a fresh host
  (QA-MISCHIEF-002-R4); the in-package test passes 3/3 at this tip.
- `profile run` and every sanction-gated landing verb (`arm`/`land`/`revert`/`selftest`/
  `battery`/`sim`) are unexercised end-to-end in dogfood; only listing/inspection is covered.
- Docs rows are held at `needs_review` by the tier-2 fix-verification cap
  (WAVE-JUDGE-CAP-1), so several doc corrections are merged but not formally closed.
- `TestLiveNoScratchLeak` has an inverse-direction (missed-reporting) red under host load
  (WAVE-SCRATCHLEAK-INV-1); CI green at this tip, full local suite green this pass.
- The published v0.1.0 archives were built with Go 1.24.13 and carry 43 stdlib findings;
  rebuilding or retracting that surface is owner-gated.

## Unblock path (in the repository driver's own order)

1. Land the toolchain bump to `go1.26.12` plus the refreshed advisory paragraph in
   `docs/RELEASE.md`; re-run the manual vulnerability check (must exit 0).
2. Run the 3x clean-machine battery for QA-MISCHIEF-002-R4 on the candidate and judge it;
   close R4 (and R3 with it).
3. Re-arm `mischief-dogfood` per MISCHIEF-OPS-010 and produce one dogfood record bound to
   the final candidate, or record an explicit owner decision to cut without it.
4. Obtain an owner statement naming v0.2.0 and the baseline commit; then cut by pushing
   the annotated tag and let the release workflow open the draft, and publish only after
   the draft's assets and `checksums.txt` verify.

## Not mutated by this pass

No tag, no Release object, no version file, no deployment, no scheduler row, no service.
Writes made by this pass are limited to: this artifact, one new board row (RELEASE-019),
one rolling-row refresh (RELEASE-013), their git carrier commit, one release-memory
record, and the delivery message.
