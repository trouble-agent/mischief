# mischief release-readiness sweep

Tick: mischief-releng-2026-11-29-15-38-50
Pass: 1 (first fire of this tick id; prior decisions carried from tick mischief-releng-2026-11-27-10-14-45 pass 1-3 + refire 4-8)
Measured at: 2026-11-29T15:43:47Z
Target: trouble-agent/mischief
Canonical checkout: /home/kara/mischief
Release remote: origin git@github.com:trouble-agent/mischief.git
Forge/client: GitHub / gh
Default branch: main
Delivery surface: scheduler tick report (no delivery-thread key for this lane exists in the mischief namespace; full key enumeration 400 keys, hasMore=false — lane prompt names none)

## Decision

NO-CUT (carried). Proposed version stays v0.2.0 (minor). The certified product candidate is unchanged since the 2026-11-27 pass-2 certification. No tag, GitHub Release, publication, deployment mutation, or force-move was performed by this pass's measurement phase.

## Tip movement classification

Prior certified candidate (from the 2026-11-27 pass-2 artifact and RELEASE-013 note history): 5497e244c6fbff5ae46ae0935b5f95fd91397330.
Current origin/main tip: e2dca8fba3a79b3b1869a6390a45050c4e00c3a4 (local HEAD == origin/main, worktree clean).
Product-path diff 5497e244..e2dca8fb with `.coding-hermes`, `releng`, `reports`, `.gitreins` excluded: exactly 5 paths, all docs/skills class — docs/dogfood/2026-11-29-load-gate-note.md, docs/dogfood/2026-11-29-profile-real-use.md, docs/dogfood/2026-11-29-profile-sanctioned-run.md, docs/dogfood/diagnostics-2026-11-29-profile.md, skills/mischief-usage/SKILL.md.
Embed proof: `grep -rn "go:embed" --include="*.go"` over the whole repo returns nothing — the binary embeds no docs or skills trees, so none of the 5 paths can reach the shipped artifact. The product tree is byte-identical to the certified candidate; the verdict carries.

## Evidence table

id | state | value
candidate | CARRIED | 5497e244c6fbff5ae46ae0935b5f95fd91397330 (certified 2026-11-27 pass 2); product tree unchanged
tip | MEASURED FRESH | e2dca8fba3a79b3b1869a6390a45050c4e00c3a4 == origin/main; bookkeeping/docs-only advance (5 paths, 0 product)
baseline | VERIFIED | v0.1.0 annotated, remote peel b123b4e6dd2541b5b4d1ce89af42ef8922bae2bb (ls-remote re-read this pass)
census | CARRIED | endpoint 5497e244: 778 total, 127 merges, 651 non-merges; feat 1, fix 22, 0 typed-bang, 0 BREAKING CHANGE -> minor. Not recounted: census endpoint unchanged by rule
semver | PROPOSED | v0.2.0 minor (carried; no product delta to re-trigger the census)
ci_tip | GREEN | run 46277084560, headSha e2dca8fba3a79b3b1869a6390a45050c4e00c3a4, completed success 2026-11-29T15:12Z; Build & Test (1.24) 16 steps, 0 failed; check-run 141390639774; 2 annotations, both warning level (Node 20 deprecation, tar cache restore)
ci_candidate | CARRIED | run 45985692032 success at 5497e244 (2026-11-27 pass 2)
ci_window | OBSERVED | one red in the last 20: run 46241570289 at 353962f39a5d (2026-11-29T08:13Z, push), failed steps "Shim .so per arch", "Shim drift gate", "Row-status drift gate", "Post Set up Go 1.24"; all later tips including the certified tip ran green, so the red is superseded and not attributed to the candidate
gitreins | UNVERIFIED | .gitreins/ exists locally but 0 files tracked (git ls-files .gitreins empty); no verdict.json names 5497e244 or e2dca8fb (commit fields read: 3bbffd8b, 1d491a8f, older); rescued-20261129 dir present = harness drift rescue today; ancestor verdicts do not certify the candidate
dogfood | BOUND-VIA-ANCESTOR (UPGRADED) | docs/dogfood/2026-11-29-profile-real-use.md and 2026-11-29-profile-sanctioned-run.md tested 6417d15ab017e52d331c653f46b46547eb3c9bbb; candidate is ancestor of 6417d15a with ZERO product-path delta (rc=0, empty diff), and 6417d15a is ancestor of the tip; sanctioned profile run executed live on an ephemeral bunker agent
dogfood_finding | OPEN | docs/dogfood/2026-11-29-load-gate-note.md (delivery 9) proves the AC-8 load gate wired and refusing, refutes MISCHIEF-DF-079's premise text; MISCHIEF-DF-079 remains pending P2 with the row owning the correction
board | STALE BINDINGS REPAIRED | RELEASE-013 structured detail still carried the 2026-11-15 state (candidate 5a3a008, ci run 43718299227, artifact pointer at the 2026-11-14 audit); repaired in this pass's carrier
blockers | SEE BELOW | QA-MISCHIEF-002-R2 pending P1 (named gate); candidate-bound GitReins unavailable; owner cut authorization posture disputed in prior passes; deployed binary stale; PROF-002 and PROF-003 now complete (blocker set shrank)
authorization | UNRESOLVED | no owner ruling recorded since the 2026-11-27 passes (events grep over RELEASE-013 history: no authorization event); RELEASE-008-era sweeps demanded explicit user authorization even for the minor cut, later audits dispute standing authority — the mechanical gates below hold the cut regardless
release-config | CARRIED | repo-owned docs/RELEASE.md + .goreleaser.yml + tag-triggered .github/workflows/release.yml (draft Release); tag push is the publication trigger; do not run gh release create beside it
registry | N/A | no npm/pyproject/Dockerfile registry channel (carried)
tags_releases | VERIFIED | remote tags only v0.1.0; GitHub Releases only v0.1.0 (2026-10-07); re-checked immediately before this pass's writes
deployed_binary | STALE | /home/kara/.local/bin/mischief reports v0.1.0, mtime 2026-10-16T14:31:43Z (fresh probe this pass); no systemd unit known
wave_census | CLEAR | newest .coding-hermes/waves manifest 2026-11-27 02:20 (2+ days old); shared tree clean before this pass's writes

## Release tooling and publication order (carried)

The repository-owned path is mandatory: push annotated v* tag to origin, .github/workflows/release.yml reruns build, vet, uncached tests, selftest, a battery cell, shim smoke proof, drift gate, GoReleaser; GoReleaser creates a DRAFT Release. The tag push is the publication action. No version-stamp file exists in-tree (snapshot builds stamp 0.0.0-SNAPSHOT-<sha>; the tag is the version surface), so a NO-CUT leaves nothing to pre-bump.

## Known issues (source for the eventual v0.2.0 notes)

1. QA-MISCHIEF-002-R2 (pending P1): TTL-owner recurrence of the reverter owner-survives-kill9 failure. Release gate. No workaround inside the product; cut is held until the fresh-agent battery closes the row.
2. QA-MISCHIEF-010 (pending P2, new 2026-11-29): clean-machine full battery — profile CLI tests fail on a clean machine.
3. MISCHIEF-DF-079 (pending P2): the profile finding document's notes[] understated the AC-8 load gate (gate proven wired by the 2026-11-29 load-gate note); row owns the correction.
4. MISCHIEF-DF-078 (pending P3): README command map omits the shipped profile workflow.
5. MISCHIEF-DF-080 (pending P3): `scratch:<path>` semantics differ between `arm` (directory) and other verbs.
6. Installed /home/kara/.local/bin/mischief is stale v0.1.0 (2026-10-16); no deployed service found.

## Blockers and unblock path (ordered, driver gate order)

1. QA-MISCHIEF-002-R2 (pending P1): the named release gate. Unblock: fresh JIT-agent clean-machine battery on the candidate tree, row closed through the board close order (commit_hash binding).
2. Candidate-bound GitReins: no verdict binds 5497e244 or the tip; the repo's .gitreins is untracked local state. Unblock: a verdict run at the candidate (or explicit owner-approved substitution), recorded under a tracked path.
3. Owner authorization posture: RELEASE-008-era rows demand explicit user authorization for any cut; later audits dispute standing minor authority. Unblock: one owner statement naming the version and baseline SHA, recorded on the owning row. (The cut remains blocked by 1-2 even if resolved.)
4. Deployed-binary staleness: informational; installer path is MSF-033's README flow, refreshed at the next cut.

## What was not mutated (measurement phase)

No source files, version surfaces, changelog, tag, GitHub Release, registry, Docker image, deployment, or force-moved ref was changed. This pass then persists: (a) this artifact, committed and pushed; (b) one RELEASE-013 repair carrier (structured detail refresh + appended pass note); (c) one release-memory record under /releng/ticks/mischief/mischief-releng-2026-11-29-15-38-50/pass-1.

## Wave budget

WAVE_BUDGET 2 unused: no attributable red gate or premise-gap is worker-dispatchable from this lane this pass — the remaining blockers are the open P1 QA gate (foreman/qa owns the battery), candidate-bound GitReins (owner/co-harness decision), and authorization (owner). Dispatching a worker would duplicate rows the foreman already owns.
