# mischief releng — RELEASE-013 pass 5 (reconciling carrier, tick mischief-releng-2026-12-01-19-51-06 pass-2)

Measured by pass-2 of tick mischief-releng-2026-12-01-19-51-06; sibling pass-1 of the SAME tick
already recorded its decision in the DuckBrain mischief namespace
(/releng/ticks/mischief/mischief-releng-2026-12-01-19-51-06/pass-1, ts 2026-12-01T20:20:21Z).
This pass independently re-measured every sibling receipt, CONFIRMED each one, and adds one
finding the sibling skipped. No new decision: the carried decision is still pass-4's
(NO-CUT, proposal v0.2.0).

## Sibling reconciliation (pass-2 of tick family)

- sibling key: /releng/ticks/mischief/mischief-releng-2026-12-01-19-51-06/pass-1
- confirmations: product delta c5c21b85..abe1e78 = 0 paths (excl .coding-hermes) — re-measured
  rc=0 empty; exact-tip CI 46723181005 success @ abe1e78 — re-read; candidate CI 46708928555 /
  check-run 142862716981 success @ c5c21b85 — re-read; remote tags only v0.1.0 — re-read;
  GitReins 17acdc83 verdict.json commit == c5c21b85, passed=true, pass_class=judged — re-read;
  no dogfood artifact in docs/dogfood/ binds c5c21b85 — re-grepped.
- the sibling declared board mutation NONE; this pass's carrier is owed by rule (below), not by
  the sibling.

## Finding the sibling skipped: stale structured bindings on RELEASE-013

The committed row detail (double-encoded string) still binds the PASS-2 state:
candidate 5497e244c6fbff5ae46ae0935b5f95fd91397330, ci.run_id 46277084560 @ e2dca8fb,
artifact mischief-releng-2026-11-29-15-38-50-final.md, evaluated_at 2026-11-29T15:43:47Z.
Pass-3 (2026-11-30) and pass-4 (2026-12-01, tick mischief-foreman-2026-12-01-17-06-44) re-bound
the candidate in foreman_note prose only (pass 4 re-binding to c5c21b85 per board commit
39b9b06; artifact sha256 3172de6665ab9bf606d9b7f265a7aa23023a662e27aef5847b1357775965cd0b,
verified in tree at abe1e78). A note-only rebind publishes stale candidate/CI fields: any reader
whose first projection is detail.candidate inherits the 2026-11-29 candidate. This carrier
repairs the structured fields together (candidate, candidate_certified_in_artifact, carrier_tip,
census endpoint, ci, artifact pointer + digest, evaluated_at) and appends the pass-5 note.

## Fresh receipts at this pass's anchor (all at tip abe1e78cb0497fe8fa3be2398aad864ae347ba1f)

- origin/main re-fetched this pass: equals local tip abe1e78; ls-remote main agrees.
- product-path delta: c5c21b85..abe1e78 excluding .coding-hermes = 0 paths. The tip advanced
  exclusively on board/evidence carries; the product candidate stays c5c21b85
  (tree-identical product surface at the tip).
- exact-tip CI: run 46723181005 (CI push, 2026-12-01T19:10:04Z) completed success at
  abe1e78; check-run 142913867237 "Build & Test (1.24)", 2 annotations (same 2-warnings
  pattern as every prior green run this window).
- candidate CI: run 46708928555 / check-run 142862716981 success at c5c21b85 (17:56Z).
- window red (health): 46720095171 failure @ 2565045 (2026-12-01T18:54Z) — board-only head
  (product delta from 6e6299f = .coding-hermes files only), failing step
  TestDaemonRefoldArmsAfterBootTTL = the INT-CI-13 load flake (pending P2, test-only
  hardening row). This is not a product red and does not touch the candidate.
- tip recount: rev-list --no-merges --count b123b4e6..abe1e78 = 712; the pass-4 census at the
  product endpoint counted 705 non-merge v0.1.0..c5c21b85 (feat=1, fix=23, typed-bang=0,
  BREAKING CHANGE footers=0). The +7 bookkeeping carries sit between endpoint and tip; the
  census still carries at the product endpoint because the product delta is 0.
- tags/releases re-read: remote tags = v0.1.0 only (annotated af9a38f -> b123b4e6);
  forge Releases = v0.1.0 only (published 2026-10-07). No v0.2.0 tag exists locally or
  remotely; nothing was force-moved.
- deployed artifact: /home/kara/.local/bin/mischief self-reports mischief v0.1.0 — still stale
  relative to c5c21b85/product tree; no service unit.

## Gate-by-gate carry (RELEASE-013 acceptance conditions)

1. QA-MISCHIEF-002-R2 (named gate row): status complete since 2026-11-30; its closing evidence
   binds a JIT-agent battery PASS at fix-bearing head 6559c38 (pre-destroy probes: mode
   systemd-run, unit ActiveState=inactive/ExecMainStatus=0) with verdicts 38d548f2 / 9a0c5f44.
   QA-MISCHIEF-CHAOS-1 is likewise closed. This arm measurably resolves in the board as bound.
2. Tag collision: no v0.2.0 ref exists — PASS.
3. Exact-head CI at the cut SHA: green at both anchors (candidate + tip) — PASS as a gate leg.
4. Candidate-bound GitReins: judge run 17acdc83 grades the candidate c5c21b85 PASS with
   pass_class=judged (local store, 2026-12-01; .gitreins remains UNTRACKED in the repo, so the
   verdict is not committed evidence — keep flagged). Dogfood binding: newest bound dogfood
   tested_sha 6417d15a predates the 25-path product delta of passes 3-4 (executor, scratch
   semantics, leak audit, recycled-pid fix); no dogfood/ artifact binds c5c21b85 — refresh owed.
5. Cut mechanics: repo-owned tag-driven flow (docs/RELEASE.md + Makefile release-dry/dist/tags +
   goreleaser + tag-triggered workflow that opens a DRAFT release). The cut is the tag push.
6. Release notes: must carry the Known issues section near the top, sourced from open rows
   (INT-CI-13 flake P2, QA-MISCHIEF-008 P3, MISCHIEF-DF-76-R1 P3, QA-MISCHIEF-CHAOS-4 blocked
   hygiene row) and this artifact at cut time.

## Blockers holding the cut (unchanged from pass 4, minus the resolved arm)

- Owner cut authorization: NOT granted. The cut itself stays owner-gated; an unanswered offer
  is not consent. No row text in this artifact constitutes authorization.
- Candidate-bound dogfood refresh on the final candidate (product moved 2026-12-01).
- GitReins verdict store untracked (candidate-bound PASS is local-only until committed).
- INT-CI-13 (pending P2, test-only flake hardening) — known-issue material for the notes.
- QA-MISCHIEF-CHAOS-4 (blocked, phantom target row hygiene), QA-MISCHIEF-008 + MISCHIEF-DF-76-R1
  (pending P3, deferred) — non-gating hygiene rows.

## Decision

NO-CUT (carried from pass 4; proposal v0.2.0 minor). This pass bought exactly one carrier: the
stale structured-binding repair plus this artifact. No tag, no Release object, no artifact
publication, no deployment, no force-move, no wave dispatch (WAVE_BUDGET 2 unused; verify-only
mandate — the flake hardening already owns INT-CI-13).
