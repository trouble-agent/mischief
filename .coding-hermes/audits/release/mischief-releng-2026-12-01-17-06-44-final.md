# mischief releng — RELEASE-013 pass 4 (bounded recheck, 2026-12-01)

Tick: mischief-foreman-2026-12-01-17-06-44. Scope: bounded recheck only — commands + artifact + row note; no sweep re-execution, no release mutation, no tag/Release/deploy.

## DECISION: NO-CUT (unchanged). Proposal: v0.2.0 (minor, unchanged).

## Candidate ADVANCE (material change since pass 3)

Pass-3 candidate pointer c63d9c4 narrowed to the 11-30 wave-prep commit; NOTE: pass-3's note carried a wrong full sha (`c63d9c4b8f82…`); the true object is `c63d9c4bd8f82981005e29b9b23c2a0b6f218cd5` (`git rev-parse`). Product moved again after it: MISCHIEF-DF-080 (3b29b80), MISCHIEF-DF-081 (83ea892), and this tick's MISCHIEF-DF-082 (merge c5c21b8, fix 49dceaa).

Candidate re-binds to `c5c21b85a745f8e97ee175984d136483ba17dae5` (= origin/main at pass-4 measurement).

## Condition recheck (row AC order)

1. QA gate: QA-MISCHIEF-002-R2 closed complete 2026-11-30 with bound verdicts 38d548f2/9a0c5f44; the fresh JIT-agent battery legs (ci-pass OK + chaos-resource OK; run_battery without the SUBDIRECTORY refusal for QA-MISCHIEF-CHAOS-1) remain OWED to the QA lane — not run this tick.
2. Tag collision: `git ls-remote --tags origin refs/tags/v0.2.0` → no ref (PASS). Only v0.1.0 exists.
3. Exact-head CI on the candidate: run for head c5c21b85 (CI, push) tracked from this tick; job/step detail cited in the row note at close (run id recorded there). Prior tips green: e229bc2 (17:43Z) and 4df6d89 (17:38Z) completed success.
4. Candidate-bound GitReins: IMPROVED, still partial. This tick's MISCHIEF-DF-082 judge run 17acdc83 grades c5c21b85 PASS (pass_class=judged) — a real verdict artifact bound to the candidate exists locally. But `.gitreins/` remains untracked (no config.yaml/verdicts in the repo tree), so the evidence lives on the scheduler host, not in the candidate tree. Fresh dogfood leg on the candidate remains OWED: the newest bound dogfood (tested_sha 6417d15, BOUND-VIA-ANCESTOR at pass 3) predates executor.go and backend_docker changes since 5497e244.
5. Cut mechanics unchanged: docs/RELEASE.md flow, tag push → tag CI → draft Release → human review. Owner cut authorization still required and NOT granted (unanswered offer is not consent).
6. Release-notes ## Known issues sourcing unchanged (open rows, QA residuals, non-blocking flakes).

## Product delta since pass-2 certified candidate 5497e244 (excl. .coding-hermes)

25 paths: README.md; catalog/profiles/README.md + 7 profile yamls; cmd/mischief/{profile_errno_test,profile_load_gate_test,profile_test}.go; docs/dogfood/2026-11-29-{load-gate-note,profile-real-use,profile-sanctioned-run}.md + diagnostics-2026-11-29-profile.md; internal/backend_docker/{docker.go,live_test.go}; internal/profile/{executor.go,executor_test.go,finding_schema_test.go,findingschema/*}; skills/mischief-usage/SKILL.md; internal/backend_docker/scratchaudit_test.go (this tick).

## Census (v0.1.0..c5c21b85)

705 non-merge commits (pass 3 measured 690 at c63d9c4). Typed subjects: feat=1, fix=23, chore=16, docs=55, test=4. Typed-bang subjects 0; line-start `BREAKING CHANGE:` footers 0 (footer scan over full message bodies). Minor bump v0.2.0 stands.

## Open items blocking a cut (unchanged)

- Fresh JIT battery legs (QA lane).
- Candidate-bound dogfood refresh on the final candidate (GitReins leg partially improved by 17acdc83).
- Owner cut authorization (owner-gated).
- QA-MISCHIEF-CHAOS-4 (blocked: phantom scheduler target path) — row hygiene.
- QA-MISCHIEF-008 (deferred, qa lane) and MISCHIEF-DF-76-R1 (deferred, needs scratch host).

## CI window note (observed)

Last runs at measurement: c5c21b85 in_progress (this tick), e229bc2 success, 4df6d89 success, be988d0 success. No open CI rot.

## Lane value

Product subtree DID change since pass 3 (25 paths vs the 5497e244 anchor), so this bounded pass-4 board record is justified under the row's own lane-value rule (skip only when the product subtree is unchanged). No release mutation performed.
