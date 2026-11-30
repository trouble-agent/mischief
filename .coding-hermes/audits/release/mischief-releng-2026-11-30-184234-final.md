# mischief releng — RELEASE-013 pass 3 (bounded recheck, 2026-11-30)

Tick: mischief-foreman-2026-11-30-18-42-34. Scope: bounded recheck only — commands + artifact + row note; no sweep re-execution, no CI traffic manufactured.

## DECISION: NO-CUT (unchanged). Proposal: v0.2.0 (minor, unchanged).

## Candidate ADVANCE (material change since pass 2)
Prior certified candidate 5497e244 is NO LONGER tree-identical to tip. Product delta 5497e244..c63d9c4 (excluding .coding-hermes):
- internal/profile/executor.go
- internal/profile/executor_test.go
- cmd/mischief/profile_load_gate_test.go
(landed by MISCHIEF-DF-079 / wave recovery, commits 2f36bfe..156ec0e, merged 2026-11-30). Carried receipts from pass 2 do not reach the new tip; the candidate re-binds to the current tip c63d9c4b8f82981005e29b9b23c2a0b6f218cd5.

## Condition recheck (row AC order)
1. QA-MISCHIEF-002-R2 gate: `git merge-base --is-ancestor 360f0440 origin/main` rc=0 PASS (row closed complete 2026-11-30 with bound verdicts 38d548f2/9a0c5f44). The fresh JIT-agent battery legs (ci-pass OK + chaos-resource OK; run_battery with SUBDIRECTORY refusal gone for QA-MISCHIEF-CHAOS-1) are STILL OWED to the QA lane — not run this tick.
2. Tag collision: `git ls-remote --tags origin refs/tags/v0.2.0` = 0 refs PASS (only v0.1.0 exists).
3. Exact-head CI on new candidate: run 46491731328 (head c63d9c4b, push-triggered by the wave prep commit) = success. NOTE: the 2026-11-30 wave merges will move the tip again; the FINAL candidate binding must re-verify exact-head CI at the eventual close SHA.
4. Candidate-bound GitReins: UNVERIFIED (no .gitreins files tracked; config absent). This tick's GitReins completions will bind verdicts to the post-merge tip — a partial improvement. Dogfood binding DEGRADED: docs/dogfood/2026-11-29-profile-real-use.md + 2026-11-29-profile-sanctioned-run.md bound tested_sha 6417d15 with previously-0 product delta; executor.go has since changed, so a fresh dogfood leg on the final candidate remains owed before any cut.
5. Cut mechanics unchanged: docs/RELEASE.md flow, tag push -> tag CI -> draft release -> human review. Owner cut authorization still required and NOT granted — the cut itself is owner-gated regardless of green gates.
6. Known-issues sourcing for release notes stays as last-pass: open rows (this tick's), QA residuals, non-blocking CI flakes.

## Census (v0.1.0..c63d9c4b)
690 non-merge commits; typed subjects: feat=1, fix=22, chore=16, docs=55, test=4, ci=1; BREAKING CHANGE: footers = 0 (footer-scanned across full message bodies; the 4 grep hits are releng commit SUBJECTS mentioning the phrase, not semver footers). Minor bump v0.2.0 stands.

## Open items blocking a cut (unchanged from pass 2 plus the new legs)
- Fresh JIT battery precondition legs (condition 1 remainder, QA lane).
- Candidate-bound GitReins verdict + refreshed dogfood on the FINAL candidate (this tick's wave helps; dogfood refresh owed).
- Owner cut authorization (owner-gated; unanswered offer is not consent).
- QA-MISCHIEF-CHAOS-4 (blocked: nonexistent target path /home/kara/wojons/mischief-chaos) — row hygiene.

## CI window note (health, observed-only)
Last 4 runs: 46491731328 success (c63d9c4b), 46484284611 success (0f3fed9d), 46483814436 failure (785fcc29), 46481657782 failure (360f0440). The two failures were the row-status drift gate (tools/check_row_drift.py) catching MISCHIEF-DF-079 citation drift on board-only closeout commits; repaired at tip 0f3fed9 (skills: mark MISCHIEF-DF-079 closed). No open CI rot.
