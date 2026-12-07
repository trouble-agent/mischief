# mischief release-readiness sweep — RELEASE-013 pass (2026-12-07)

Tick: mischief-foreman-2026-12-07-09-13-05 (foreman-direct sweep; no workers dispatched — WAVE_BUDGET 12 unused, serial/verification work only).
Repo: github.com/trouble-agent/mischief. Base: v0.1.0 (peeled b123b4e).

## DECISION: NO-CUT. Proposal: v0.2.0 (minor, unchanged).

Owner cut authorization is still NOT granted (the cut stays owner-gated regardless of gate state), and candidate-bound dogfood refresh + a tracked GitReins verdict store remain owed. No tag, Release, artifact publication, or deployment mutation was performed.

## Anchors

- Measured candidate / tip: f0136d70ab01d8b48b98a8ccf7e8f42588ab5f4d (origin/main, parity 0/0 at probe time).
- Prior certified candidate (2026-12-06 pass, artifact mischief-releng-2026-12-06-05-09-17-final.md): fb3683ad8fbf3c38c55c9dce11659596e2a76e27.
- NOTE (sibling duplicate): the 2026-12-06 pass also existed as unlanded commit 6fee35e on branch wt/RELEASE-013; its artifact blob (35c6d8b) is byte-identical to the copy main landed via 745752e. The branch carries zero unlanded content — spent residue, left as evidence.

## Product delta fb3683a..f0136d7 (11 paths; .coding-hermes excluded)

Prior candidate receipts do NOT carry to the new tip. Delta landed by SANCTION-001 (impl), MISCHIEF-OPS-005 (registry-drift census), and skill/docs touch-ups:

- .github/workflows/ci.yml
- Makefile
- internal/doctor/checks.go, internal/doctor/doctor.go, internal/doctor/rails_test.go, internal/doctor/seams_test.go
- internal/sanction/home_residue_test.go, internal/sanction/sanction.go
- skills/mischief-usage/SKILL.md
- tools/check_registry_drift.py, tools/check_registry_drift_test.py

## Census (v0.1.0..f0136d7)

- 774 non-merge commits; typed subjects: feat=1, fix=26; BREAKING CHANGE: footers=0 (line-start scan over full bodies). No typed-bang subjects. Minor bump v0.2.0 stands; no major implied.

## Condition recheck (row AC order)

1. QA-MISCHIEF-002-R2 gate: row complete 2026-11-30, commit_hash 360f044034ab01b6c2a5d9a2b5c0ddfd927a933f; `git merge-base --is-ancestor 360f0440 origin/main` rc=0 PASS. JIT-agent battery legs recorded at close (PASS at 6559c38, verdicts 38d548f2/9a0c5f44). RESOLVED.
2. Tag collision: `git ls-remote --tags origin refs/tags/v0.2.0` = 0 refs (only v0.1.0). PASS.
3. Exact-head CI on the candidate: run 47764144113, push-triggered, headSha f0136d7, completed success (plus 47763971966 on ba7ac05 and 47762942015 on a47c41c — 5/5 recent main runs success). PASS.
4. Candidate-bound GitReins: prior verdict 17acdc83 (PASS, judged) grades c5c21b85 — SUPERSEDED by the candidate move; this pass runs a fresh standalone judge against the post-commit ledger tip and binds the run id in a follow-up ledger commit. Store remains untracked (`git ls-files .gitreins | wc -l` = 0) — tracked-export gap filed as MISCHIEF-OPS-006. Dogfood binding DEGRADED: docs bind tested_sha 6417d15 (BOUND-VIA-ANCESTOR held through 12-01), but `git diff 6417d15..origin/main --name-only -- . ':!.coding-hermes'` = 49 product paths since — a fresh candidate-bound dogfood leg remains OWED before any cut.
5. Cut mechanics unchanged: docs/RELEASE.md flow, `git tag -a v0.2.0` + push (tag-triggered release.yml → goreleaser → DRAFT release → review). NOT a `gh release create` path. Owner authorization required and absent.
6. Known-issues sourcing: see below.

## Local gates at the candidate (this tick)

Detached worktree at f0136d7 (/home/kara/.hermes/cache/scratch/mischief-releng-20261207-0913/wt), real non-symlink TMPDIR, `env -u GOTMPDIR`, single-owner serial (no workers/judges concurrent):

- `go build ./...` rc=0
- `go vet ./...` rc=0
- `go test ./... -count=1` rc=0 — all packages ok (largest: internal/daemon 42.3s, internal/reverter 24.2s, internal/selftest 7.2s)
- `goreleaser check` rc=0 — 1 configuration file(s) validated

## Board census at the tip (committed tree f0136d7)

294 rows: 286 complete / 2 pending (NEVER-DONE fixture + RELEASE-013) / 1 blocked (QA-MISCHIEF-CHAOS-4, phantom scheduler target) / 1 review (QA-MISCHIEF-008, ui-probe detector gap) / 4 closed. Zero open P0/P1 product rows — the open-gate picture that held earlier passes has fully drained.

## Known issues (release-notes feed, measured)

- QA-MISCHIEF-008 (review): full QA battery ui-probe cannot exercise the documented Go serve surface (detector gap).
- QA-MISCHIEF-CHAOS-4 (blocked): mischief-chaos-qa scheduler target is a nonexistent path — row hygiene, owner/PM-gated.
- INT-CI-5 flake class (hardened a014b8b, complete): docker:oom `docker update --memory` runc openat2 EPERM refusals on GitHub runners — intermittent, capability-classified.
- Stale deployed binary: /home/kara/.local/bin/mischief self-reports v0.1.0 (no service unit).
- Candidate-bound dogfood refresh owed on the final candidate (49 product paths since tested_sha 6417d15).
- Candidate-bound GitReins verdicts are host-local (untracked .gitreins) — MISCHIEF-OPS-006 owns the tracked export.
- Hygiene observation (recorded, not filed this tick — NEVER-DONE files one row per tick): MSF-019's "zero absolute home paths in tracked files" acceptance has ERODED on the public repo — `git grep -c "/home/kara" origin/main -- .coding-hermes/board/tasks.jsonl .coding-hermes/board/events.jsonl` = 166 + 61 hits (board prose only; no source/doc file hits surfaced this pass). Owner/PM may re-file a scrub row.

## Unblock (unchanged in substance)

1. Owner cut authorization ruling.
2. Candidate-bound dogfood refresh on the final candidate.
3. Tracked GitReins verdict store (MISCHIEF-OPS-006) or an accepted equivalent gate.
4. Re-run releng at the final stable candidate, then docs/RELEASE.md flow only with gates + authorization present.
