# README-14 closeout evidence — 2026-12-03

Tick: mischief-foreman-2026-12-03-11-25-49
Commit under test: 860301921d93fb4b598bf28cfb3d5dd7db7d3620
Base: fb7a049b94ae897f7c93ef3c9bf9d926e2ceb289 (main at tick start; CI green)

## Disposition

Foreman-direct docs fix. Both worker front-ends failed before dispatch:
`hermes -z` -> "Gateway connection failed; no local fallback";
`hermes chat -q` -> "Gateway did not answer session.create".
The change is a single README file, so the foreman executed it directly per
SUPPORT-AGENT ROUTING and the single-file exception. No worker branch or wave
worktree was created.

Plan review: unavailable on the same gateway failure after two attempts
(`plan-unreviewed`); plan preserved at
`/home/kara/.hermes/cache/scratch/mischief-tick-2026-12-03-11-25-49/plan.md`.

## Release-asset verification (fresh HOME)

Published asset downloaded from the v0.1.0 GitHub release and extracted into
an empty HOME. Exact observed output:

```
asset_sha256=f07e790582e7d9fc8abaed3d9ffecf868439580a5d1c86ac60e184143b801a32
version_output=mischief v0.1.0
run_dir: <fresh>/.mischief/runs/default
boot_id: 13ce1930d6d165d3
holds: 0
proofs: 0
status_exit=0
written_files:
.mischief/runs/default/boot.json
.mischief/runs/default/reverter.jsonl
```

This confirms the reported defect: the published v0.1.0 asset does not
implement the absent-state + exit-1 contract. That contract landed after the
tag in d51d65e (and 20d343a for the QA port allocation).

## README correction

README.md now states the release boundary in both places:
- Option A release checks name v0.1.0's observed status output and exit, the
  asset sha256, and the post-v0.1.0 commit d51d65e.
- The later absent-state section is qualified "v0.1.1+ (commit d51d65e or
  later)" and points back to the v0.1.0 observation.
- A complete `ch:trace row=README-14` marker is present beside the section.

## Gates

`go test ./cmd/mischief -run TestDocumentedOperationsCommandsRun -count=1`:
`ok github.com/trouble-agent/mischief/cmd/mischief 0.621s`

`make docs-check`:
- row-drift: PASS — scanned 2 prose files, resolved 31 references against 288 board rows
- gen-docs: OK — 0 stale twins
- cli-table: PASS — 24 commands, 0 mismatches, 0 warnings
- binary built as `bin/mischief (mischief fb7a049b94ae, toolchain go1.26.9)`

## Notes

- The README blob before the change was `22a03bd3e60c0252b8103fc96ce430e6c2a47f75`.
- The evidence file is committed in the board-close commit that follows the
  product commit; the product commit is 8603019.
