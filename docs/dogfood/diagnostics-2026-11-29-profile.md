# Mischief dogfood diagnostics — 2026-11-29

This tick exercised the profile discovery surface at commit `6417d15ab017e52d331c653f46b46547eb3c9bbb`.

Observed commands and outcomes:

- `make bin` → exit 0; binary stamped `6417d15ab017`.
- `./bin/mischief profile list --profiles-dir catalog/profiles` → exit 0; nine profile IDs printed.
- `env -u MISCHIEF_SANCTION -u MISCHIEF_SANCTION_FILE ./bin/mischief profile run storage/short-write --target scratch:/tmp/mischief-profile-target-20261129-0553 --json --seed 7 --profiles-dir catalog/profiles --catalog-dir catalog/faults` → exit 2; fail-closed `host_not_sanctioned`, no write.
- `hyperfine --warmup 3 --runs 20 './bin/mischief version >/dev/null'` → mean 3.1 ms ± 0.4 ms.
- `hyperfine --warmup 3 --runs 20 './bin/mischief profile list --profiles-dir catalog/profiles >/dev/null'` → mean 3.1 ms ± 0.2 ms.

Detached install evidence:

- Evidence directory: `/home/kara/.hermes/qa/evidence/mischief/qa-20261129T061514Z`
- Evidence SHA-256: `ec0d162358bceffcb76a702d5c3997887f27468adda9eddca3b8408d3c2d63e4`
- Evidence rows: 28 merged, 24 agent rows.
- Native fresh-install, vet, tests, and upgrade passed.
- `ci-pass`/act is UNVERIFIED for workflow grading: the agent log records `selftest_not_green` / missing selftest state; native tests passed.
- UI probe was informational and did not exercise the Go daemon; existing owner `QA-MISCHIEF-008`.
- Agent `45dd0230` teardown was verified by list absence, `info` returning `not_found`, and local key absence.

Finding: `MISCHIEF-DF-078` records that README.md:47's command map omits the shipped `profile run` and `profile list` workflow even though the PRD documents it at docs/prd/mischief-v0.1.md:188-189.
