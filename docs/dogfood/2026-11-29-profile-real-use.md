# mischief dogfood — 2026-11-29

Tick: `mischief-dogfood-2026-11-29-05-53-32`
Product: `mischief`
Tested commit: `6417d15ab017e52d331c653f46b46547eb3c9bbb`

## Promise

A new operator can discover the shipped fault-injection workflows from the README, build the CLI, list available profiles, and run a profile against a sanctioned scratch target with a truthful finding and exit code.

## Real use

The current checkout built successfully with the documented target:

`make bin`

The generated binary reported `mischief 6417d15ab017`.

The shipped profile surface worked directly:

`./bin/mischief profile list --profiles-dir catalog/profiles`

returned nine profile IDs and exited 0:

`auth/session-faults`, `batch/pipeline-resume`, `batch/sink-backpressure`, `database/durability`, `linux/error-handling`, `mobile/api-resilience`, `mobile/offline-write`, `serverless/function-faults`, and `storage/short-write`.

The README's command map at `README.md:47` lists the core and evidence verbs but does not mention either `profile run` or `profile list`. The README contains no other profile workflow. The PRD does document both commands at `docs/prd/mischief-v0.1.md:188-189`, and the agent usage skill does too, so the capability is discoverable only after a user leaves the README. This is filed as `MISCHIEF-DF-078`.

A profile execution attempt from the controller was intentionally run with sanction variables removed:

`env -u MISCHIEF_SANCTION -u MISCHIEF_SANCTION_FILE ./bin/mischief profile run storage/short-write --target scratch:/tmp/mischief-profile-target-20261129-0553 --json --seed 7 --profiles-dir catalog/profiles --catalog-dir catalog/faults`

It exited 2 with `host_not_sanctioned` and `nothing was written`, as required. No fault was landed on the scheduler host. A sanctioned profile execution was not attempted locally; the install battery is not a sanctioned mischief execution plane.

## Performance

Measured at tested commit on the controller with `hyperfine --warmup 3 --runs 20`:

`./bin/mischief version >/dev/null`: mean 3.1 ms, standard deviation 0.4 ms, range 2.6–3.9 ms, 20/20 successful runs.

`./bin/mischief profile list --profiles-dir catalog/profiles >/dev/null`: mean 3.1 ms, standard deviation 0.2 ms, range 2.8–3.8 ms, 20/20 successful runs.

The isolated-HOME first-process arms were approximately 0.00 s and did not provide controlled OS-cache-cold evidence. The measured operations are below user-noticeable latency, so no performance row or profile was warranted.

## Fresh-machine install leg

The detached `bunker-qa.sh` leg ran against the exact tested commit on agent `45dd0230` at `bunker-mvp` and reached terminal collection. Evidence: `/home/kara/.hermes/qa/evidence/mischief/qa-20261129T061514Z`, SHA-256 `ec0d162358bceffcb76a702d5c3997887f27468adda9eddca3b8408d3c2d63e4`, 28 merged rows / 24 agent rows.

Native fresh-machine cells passed: toolchain bootstrap, fresh install, `go vet ./...`, and `go test ./... -count=1`. Upgrade from v0.1.0 passed. Docker and Compose cells were N/A or safety-skipped; chaos-resource passed; chaos-errorpath passed; chaos-disconnect was informational.

The act CI cell failed because the product's L1 rail reported `selftest_not_green` / `selftest is "missing"` for the listed primitives. The native suite passed, so this act result is not treated as a product regression or a green install claim. The act arm is UNVERIFIED for the workflow verdict. The UI probe was informational and did not exercise the documented Go daemon surface; that is already owned by `QA-MISCHIEF-008`. The JIT-agent reverter recurrence remains owned by `QA-MISCHIEF-002-R2`.

Teardown was verified: `bunker destroy 45dd0230 --server bunker-mvp` completed, `bunker list --server bunker-mvp --status all` no longer listed the agent, `bunker info 45dd0230 --server bunker-mvp` returned `not_found`, and the local agent key was absent.

## Verdict

PROMISING-BUT-ROUGH. The CLI builds, profile listing works, refusal behavior is fail-closed, native fresh-machine build/vet/test works, and the measured headline operations are fast. The README does not expose the newly shipped profile workflow, and a sanctioned profile execution remains unverified because it must run on an ephemeral sanctioned host.

Unchanged product surface: no source code, visibility, permissions, credentials, scheduler state, or real target data was changed. Only the integration report, diagnostics trail, usage skill, board finding, and dogfood log were written.

ch:trace row=MISCHIEF-DF-078 spec=docs/prd/mischief-v0.1.md#188-189 wave=none:dogfood test=cmd:make-bin+profile-list+unsanctioned-profile-refusal+hyperfine evidence=/home/kara/.hermes/qa/evidence/mischief/qa-20261129T061514Z witness=live:HEAD-6417d15ab017+profile-list-9+native-install-vet-test-pass+teardown-verified verdict=PROMISING-BUT-ROUGH install=COLLECTED act=UNVERIFIED
