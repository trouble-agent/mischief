# mischief — operator reference: sanction, reverter, shim + daemon-metrics environment variables

Every environment variable in the `MISCHIEF*` / `MCFAULT*` families that the
shipped binary reads has a section below: what it does, who sets it, its
default, safe override values, a troubleshooting note, and whether it is a
**supported knob** (documented, stable, safe to set in production) or
**internal-only** (set by the binary itself; do not set it by hand outside
tests/debugging). One family member is NOT read by the shipped binary: the
test-only `MISCHIEFD_TEST_OWNER_CHILD_DIR` (its own section below) is read only
by the daemon package's test binary — `internal/daemon/owner_test.go`'s
`TestMain` intercepts a test run when it is set — and is documented separately
so the inventory below stays complete without implying an operator knob. The
inventory is mechanical and the claim is kept true by construction:
`grep -rhoE '"(MISCHIEF[A-Z0-9_]*|MCFAULT[A-Z0-9_]*)"' --include='*.go' cmd
internal | sort -u` must resolve to exactly the variable sections below (its
one non-variable hit, bare `"MISCHIEF"`, is a test fixture in
`internal/battery/findingid_test.go`, not an env read). Variables outside
those families that mischief only touches incidentally — it sets `LD_PRELOAD`
and reads `PATH` (via `exec.LookPath` for external binaries), `HOME`
(home-dir lookup), and `XDG_RUNTIME_DIR` (reverter probe) — are standard
environment, not mischief knobs, and appear only in "Related variables" where
relevant. The operator runbook for the daemon metrics surface (unit files,
metric families, scraping) lives in `docs/OPERATIONS.md`. The sanction
variables are the exception to the
old "you never need any of these" rule: they are host-admission controls, and
one of the two sanction halves must admit the host before a gated verb can run.

**The one-line rule:** for reverter and shim variables, if you are arming a
fault or running the CLI, you never need to set them by hand. The CLI derives
their values; they exist so the detached owner process and the LD_PRELOAD shim
can carry their orders across a process boundary. The sanction pair below is
different: it supplies the explicit host sanction that the CLI checks before
fault-landing work. Setting reverter or shim variables by hand outside tests
reproduces what the CLI already does — and can fight it.

---

## Sanction gate: host admission (SPEC-13)

The sanction gate runs before target resolution and before any fault-landing
work. Either the environment half (`MISCHIEF_SANCTION=1`) or a readable marker
file containing a reason line admits the host. The two halves are documented
separately below because they have different inputs and defaults.

### MISCHIEF_SANCTION — supported knob

- **Purpose:** explicit environment-variable admission for a sanctioned host.
- **Accepted value:** exactly `1` (`MISCHIEF_SANCTION=1`) is the only
  sanctioning value. `true`, `yes`, `0`, an empty value, and any other value do
  not sanction the host; there is no truthiness conversion.
- **Default / absence:** unset, which does not admit the host by this half.
  The file half may still admit it when its marker is readable and has a reason
  line.
- **Fail-closed result:** if neither half admits the host, the CLI returns
  `host_not_sanctioned` with exit **2** and writes nothing — no journal entry,
  state file, or marker. The refusal names this variable and the value `1`.
- **Troubleshooting:** an unexpected refusal means this variable is not exactly
  `1`, or the marker-file half is also absent/reasonless. Sanitize both
  variables when testing refusal: `env -u MISCHIEF_SANCTION
  -u MISCHIEF_SANCTION_FILE ...`.

### MISCHIEF_SANCTION_FILE — supported knob

- **Purpose:** override the path of the host sanction marker file.
- **Default / override:** when unset, mischief reads
  `/etc/mischief-sanction`. When set, its value replaces that default, including
  an explicitly empty value (which leaves only the environment half able to
  admit the host).
- **Marker requirement:** the selected file must be readable and contain a
  reason line: the first non-empty, non-comment (`#`) line. An empty,
  whitespace-only, or comment-only marker still refuses; it is not a warning.
- **Fail-closed result:** without either `MISCHIEF_SANCTION=1` or a valid
  reason-bearing marker, the CLI returns `host_not_sanctioned` with exit **2**
  and writes nothing — no journal entry, state file, or marker. The refusal
  names the selected marker path and this override variable.
- **L1-container recipe:** `/etc` is normally not writable in an L1 container.
  Follow `README.md`'s **First sanctioned run (the L1 container recipe)** (the
  same recipe is described in `docs/TEST-PLANE.md`):

  ```sh
  printf "%s\\n" "sanctioned: ephemeral L1 container for mischief selftest" > "$HOME/mischief-sanction"
  export MISCHIEF_SANCTION_FILE="$HOME/mischief-sanction"
  export MISCHIEF_SANCTION=1
  mischief selftest --all
  ```

  The marker line is required even when the environment half is not used; the
  recipe's `MISCHIEF_SANCTION=1` is shown explicitly because it is the only
  accepted environment value.

Source of truth: `internal/sanction/sanction.go` (`EnvSanction`,
`EnvSanctionValue`, `EnvSanctionFile`, `DefaultMarkerPath`, `parseReasonLine`,
and `Check`), its tests in `internal/sanction/sanction_test.go`, and
`docs/SPEC-PLAN.md` §SPEC-13. The implementation's read-only check is pinned by
`TestSanctionCheckWritesNothing`; refusal exit mapping is pinned by
`TestRefusalTextNamesHostAndMissingMarker`.

The reverter journal lives in the active run dir: `~/.mischief/runs/default`
unless a verb's `--dir` flag overrides it. That is the shared default of the
journal-touching verbs (arm, status, revert, serve) and of the reverter
package's `DefaultDir` fallback (internal/reverter).

Where the behavior lives: `internal/reverter/owner.go` (reverter variables) and
`internal/backend_signal/rule.go` + `tools/shim-extracted.c` (shim variables).

---

## Reverter: TTL revert path and the owner request channel

The reverter arms a hold and records the expiry in the journal. **The shipped
revert path is the serve daemon**: `mischief serve` watches the journal and,
when a hold's TTL expires, performs the measured revert — run the daemon, or
nothing reverts. The machinery to instead spawn a detached owner process (a
watchdog that outlives the CLI — systemd-run transient service when the user
manager is reachable, otherwise a setsid child) that sleeps until the expiry
and performs the measured revert exists and is reachable as `mischief
__owner`, but no shipped verb calls it (`Lifecycle.Detach` has no production
caller). The first three variables are the **env
fallback channel** for the owner request: the argv flags (`__owner -dir …
-hold … -expiry …`) are primary, the env only fills flags the parser finds
missing. The journal is the durable source of truth — a stale value here can
name *which* hold to act on, but every fact the owner acts on (inverse, check,
fault) is re-read from the journal bytes, not from the env.

### MISCHIEF_REVERTER_DIR — internal-only

- **Purpose:** absolute path to the reverter journal directory. Tells the
  detached owner which journal to open.
- **Who sets it:** the CLI, in `ownerEnvPairs`, when spawning the owner child
  (both detach shapes: systemd-run and setsid).
- **Default / absence:** unset for the CLI process itself. If the owner-side
  parser finds no `-dir` flag and this env is unset, the owner exits with
  `owner: dir missing (flag or MISCHIEF_REVERTER_DIR)`.
- **Safe override:** none. There is no correct hand-set value: the argv flag
  is primary, so an env value is silently ignored whenever the flag is
  present, and a wrong env value with a missing flag points the owner at the
  wrong (or nonexistent) journal. Treat any non-empty value on a production
  process as an anomaly.
- **Troubleshooting:** owner dies immediately with `dir missing` → the argv
  construction failed; check the detach spawn, not this env. Owner opens a
  journal you did not expect → a stale exported value from an earlier shell
  survived into the owner's ambient environment; the owner's env is
  `os.Environ() + ownerEnvPairs`, so leftovers from the arming shell propagate
  into the detached child.

### MISCHIEF_REVERTER_HOLD — internal-only

- **Purpose:** hold ID selector for the owner to act on.
- **Who sets it:** the CLI, in `ownerEnvPairs`, together with DIR/EXPIRY.
- **Default / absence:** unset. Owner-side fallback when `-hold` is absent;
  both missing → `owner: hold missing (flag or MISCHIEF_REVERTER_HOLD)` and
  the owner exits.
- **Safe override:** none (same reasoning as DIR — argv-primary).
- **Troubleshooting:** same stale-ambient-env failure as DIR. Also: if the
  named hold was deleted between spawn and expiry, the owner reports
  `ErrNoHold` ("no live hold for selector") — that is a reported outcome, not
  a crash; check the journal, not the env.

### MISCHIEF_REVERTER_EXPIRY — internal-only

- **Purpose:** wake time for the owner, as a **Unix nanosecond** integer
  (`time.Unix(0, n)` on the owner side). Note the unit: nanoseconds, not
  seconds or milliseconds — a seconds-valued value wakes the owner in the
  distant past.
- **Who sets it:** the CLI, in `ownerEnvPairs`.
- **Default / absence:** unset. Owner-side fallback when `-expiry` is absent;
  both missing → `owner: expiry missing (flag or MISCHIEF_REVERTER_EXPIRY)`.
  Unparseable → `expiry from MISCHIEF_REVERTER_EXPIRY: <parse error>`.
- **Safe override:** none by hand. The expiry is seconds-truncated
  (ceil) into the systemd-run `RuntimeMaxSec` bound, so an env value that
  disagrees with the argv flag is silently ignored; the owner wakes at the
  argv value, not yours.
- **Troubleshooting:** owner exits instantly with an expiry parse error → a
  stale ambient value (seconds instead of ns is the classic) from the arming
  shell. Owner reverted at the "wrong" time → it woke exactly when the argv
  said; audit the arming command, not the env.

### MISCHIEF_REVERTER_DETACH_MODE — internal-only (debug pin)

- **Purpose:** forces the detach shape used to spawn the owner outside the
  CLI's fate. Values: `setsid` → double-fork setsid child re-exec'ing the
  binary's `__owner` branch; `systemd-run` → `systemd-run --user --collect
  --unit=mischief-owner-<hold-id> -p RuntimeMaxSec=<ttl+margin> <self>
  __owner …` (transient service, returns immediately).
- **Who sets it:** tests, and an operator debugging the owner shape.
- **Default:** empty. The CLI probes: with a usable `XDG_RUNTIME_DIR`
  containing a systemd user runtime dir, it uses systemd-run; a degraded user
  session falls through to setsid. The env is a **hint, never a new code
  path** — unknown values are ignored and the natural probe order applies.
  Matching is `TrimSpace`+`ToLower`, so `Systemd-Run ` still pins.
  (Wording note for docs reviewers: the source comment mentions the
  `--scope` form; `detachSystemdRun` actually builds the transient-service
  form because `--scope` runs inside the caller's terminal session and
  deadlocks the arming CLI. The transient-service description above is the
  real behavior; see owner.go's `detachSystemdRun` comment.)
- **Safe override:** `setsid` and `systemd-run` only. `setsid` is the right
  pin when the user manager is degraded or flaky (a mispredicted probe would
  otherwise fall through to setsid late, or fail hard if systemd-run itself
  errors: `ErrNoOwner: systemd-run: …`).
- **Troubleshooting:** `ErrNoOwner: systemd-run: …` on a host with a flaky
  user manager → pin `MISCHIEF_REVERTER_DETACH_MODE=setsid`. Owner visible
  as a `mischief-owner-<hold>` transient unit with `RuntimeMaxSec` bounding
  its life — expected in systemd-run mode; the user manager reaps it, and
  `--collect` GCs the failed unit after exit.

### MISCHIEF_REVERTER_SYSTEMD_RUN_FAKE — tests-only internal variable

- **Purpose:** selects the synthetic `systemd-run` backend used by reverter
  regression tests to reproduce systemd exec-formation outcomes without a
  real user manager.
- **Who sets it:** tests only. The value must name an executable probe file;
  otherwise the real `systemd-run` and `systemctl` binaries are used.
- **Production boundary:** this is **not an operator knob**, is not a
  supported production override, and must not be exported in production. It
  exists solely as a package-internal test seam; operators should use the
  supported CLI behavior or the internal debug pin above instead.
- **Default / absence:** unset. An unset value, an empty value, a missing
  file, a directory, or a non-executable file leaves the real backend active.
- **Troubleshooting:** if a test unexpectedly invokes real systemd, verify
  that the test probe path is executable. Do not set this variable to alter a
  production reverter run.

---

## Shim (backend `shim`): rule, budget, proof

The LD_PRELOAD shim intercepts `write` (v0.1 implements exactly that syscall)
and fails matching writes with a named errno. Three variables arm it. The rule
text (`MCFAULT`) is exactly three slots `sys:pattern:errno`, parsed greedily
between the first and last colon so absolute paths with colons work; budget
and proof deliberately travel in their own variables so the three-slot parsing
rule never has exceptions.

### MCFAULT — supported knob

- **Purpose:** the rule text `sys:pattern:errno`. v0.1: `sys` must be
  `write`; `errno` is one of the closed vocabulary `EIO, ENOSPC, EACCES,
  EDQUOT, ENOMEM, EINTR, ETIMEDOUT, EAGAIN, EPIPE` (unknown names are refused
  at parse time — a silently-different fault is a green-but-meaningless run).
  The pattern must be an **absolute** exact path, or an anchored form:
  `dir:*` (prefix: the dir itself or anything under it, path-boundary at
  `/`, never matches `dir.txt.evil`) or `*:name` (suffix: the name or
  anything ending in `/name`, never matches `xcache.tmp`). Bare substrings
  and mixed wildcards (`a*b`) are refused (the MSF-028 contract).
- **Who sets it:** the CLI via `Rule.Env`, prepended with the shim library
  path in `LD_PRELOAD`; reads by the shim's constructor.
- **Default:** none — this variable *arms* the shim. Without `MCFAULT` the
  shim loads inertly (constructor returns early, `loaded=0`, every `write`
  passes through untouched). A rule that fails the Go-side parse never
  reaches a child: arm refuses, or errors name the offending field.
- **Safe override:** rule text of the same shape as the CLI generates. The
  only hand-set scenario worth recommending is inert-by-absence: leaving it
  unset makes the shim harmless. Malformed values fail safe: fewer than 3
  slots, oversized fields, or a syscall other than `write` leave the shim
  loaded but inert (the C constructor's early-return) — note this is the
  *C-side* behavior; the *Go-side* parser refuses with a named error instead,
  so CLI-armed runs never see the inert case silently.
- **Troubleshooting:** target ran but proof counter shows `hits=0` → the
  rule parsed but never matched: wrong path shape (relative pattern refused
  by the Go parser; the C shim would just never match) or the target writes
  through a different fd/path than expected — check `/proc/<pid>/fd` readlink
  targets, which is what the shim matches against. Go-side parse errors name
  the offending slot (`unknown errno`, `unsupported syscall`, `not an
  absolute path`, `mixes a wildcard…`).

### MCFAULT_BUDGET — supported knob

- **Purpose:** how many matching writes may fail. `N` = the first N matching
  writes fail, then writes pass through; `0` = the armed-but-never-fires
  rule (an expressible no-op arm for AC-3-style testing); absent = unlimited
  (-1).
- **Who sets it:** the CLI via `Rule.Env` — omitted entirely when the budget
  is unlimited (negative), emitted as `MCFAULT_BUDGET=N` otherwise.
- **Default:** unlimited (shim `rule_budget = -1`). In the Go API the
  default flows from `ParseRule` (budget -1); `WithBudget(n)` requires
  `n >= 0` — a negative hand-set value is refused Go-side, and the C shim
  only assigns from a non-empty string (`atoi` of garbage is possible
  C-side, another reason hand-setting is a test-only move).
- **Safe override:** `0` to N. `MCFAULT_BUDGET=0` is well-defined
  (armed, never fires; grading reports no_op), useful for verifying the
  arming path without touching the target. Deleting the variable is the
  supported way to get unlimited.
- **Troubleshooting:** fault stopped landing partway through a run → the
  budget was consumed (`hits` reaches `rule_budget`, later writes pass
  through); the proof counter records `hits=N`. Budget seemingly ignored →
  check whether the variable is actually present in the child's env (omitted
  = unlimited by design); `LD_PRELOAD` + `MCFAULT` may also be missing from
  a daemonized child's env if something scrubs the environment across the
  daemonize boundary.

### MCFAULT_PROOF — supported knob

- **Purpose:** the landed-proof counter file. On every hit the shim opens it
  (truncating) and writes `hits=<n> rule=<sys>:<pattern>:<errno>`, so a run
  can distinguish "fault landed" from "fault never landed" — the anti-gaming
  contract (AC-3): Prove grades `no_op`/FAILED when the counter is missing
  or `hits < 1`.
- **Who sets it:** the CLI: `ArmShim` derives it
  (`DeriveProofPath`: `sha256(canonical rule text)`, hex, first 16 chars,
  file `mc-proof-<hash16>.jsonl` in the run dir) and the derived path MUST
  travel in the env — a counter-less shim cannot prove anything.
- **Default:** derived per rule (above). Note the implication: two different
  rules never share a counter; the same rule is idempotent.
- **Safe override:** only inside a test where you also control the grading
  side: point it at a scratch path **outside the rule's own pattern** — the
  proof path is always self-excluded (a write to the proof path never
  matches the rule, whatever the pattern says), but ArmShim refuses to arm
  when a hand-set proof path matches the rule's own pattern (MSF-028 guard).
  Never point it at a file the target might also write.
- **Troubleshooting:** `no shim counter file with hits >= 1 at <path>` → the
  fault never landed (or the proof path was scrubbed from the child's env);
  that verdict is a FAILED no_op, by design — fix the arm, don't bypass the
  check. Counter shows hits but the target seems unaffected → re-read the
  rule: the shim fails `write()` with the named errno; a target that treats
  EIO as retryable may survive by design, which is the point of the verdict.

---

## Serve daemon: metrics surface (mischief serve)

`mischief serve` deliberately serves no HTTP on its health path, so the
metrics surface is a separately bound listener exposing Prometheus text at
`GET /metrics` (MISCHIEF-OPS-001). One variable selects its address.

### MISCHIEFD_METRICS_ADDR — supported knob

- **Purpose:** listen address for the daemon's metrics exposition
  (`GET /metrics`). Loopback-only by design: the surface is for a monitor on
  the same host (or an authenticated proxy), never a public socket.
- **Who sets it:** the operator. `mischief serve` reads it once at startup
  (`metricsAddr`, `cmd/mischief/main.go:621`) and, unless disabled, binds the
  listener in a background goroutine and prints
  `mischiefd: metrics=http://<addr>/metrics`.
- **Default:** `127.0.0.1:9464` (`DefaultMetricsAddr`,
  `internal/daemon/metrics.go:38`).
- **Accepted values:** the raw value is whitespace-trimmed, then: unset or
  empty → the loopback default; `off` or `disabled` → the metrics surface is
  not bound at all; anything else is used as the literal listen address. The
  disable words are lowercase-exact — `OFF` does not disable, it is treated
  as an address (and then simply fails to bind).
- **Failure mode — logged and non-fatal:** a bind failure (port taken, bad
  address) is printed once to stderr as
  `serve: metrics: daemon: metrics listen …` and the daemon keeps running:
  losing the metric surface must never stop containment, so revert and health
  behavior are unaffected. Metrics silent + daemon alive → check this
  variable first (troubleshooting row in `docs/OPERATIONS.md`).
- **Where else documented:** `docs/OPERATIONS.md` § "Metrics endpoint
  (MISCHIEF-OPS-001)" — the variable's table row is `docs/OPERATIONS.md:75` —
  including a systemd unit example and the full `mischiefd_*` metric-family
  table.

### MISCHIEF_QA_SERVE / MISCHIEF_QA_RUN_DIR / MISCHIEF_QA_PORT — QA battery contract (not read on the operator surface)

- **Purpose:** arms the repo-declared QA contract the fleet QA battery needs
  (QA-MISCHIEF-008). The battery derives a go.mod repo's start command from
  its shape and runs `go run ./cmd/mischief` with NO subcommand, which is the
  usage banner and exit 2 — so the ui-probe cell could only record "start
  command is not a long-running server" and never exercised the documented
  daemon. With `MISCHIEF_QA_SERVE=1`, a no-argument invocation routes to the
  `serve` verb (`qaServeArgs`, `cmd/mischief/qa_serve.go`) against
  `MISCHIEF_QA_RUN_DIR` (default `<cwd>/.mischief-qa-run`), so the probe starts
  the real daemon with an isolated run dir and an HTTP surface to measure.
- **Who sets it:** `scripts/bunker-qa-mischief.sh` — it exports both plus
  `MISCHIEFD_METRICS_ADDR` and `BUNKER_QA_UI_PORTS` before it execs the
  harness (the harness resets `BIN`, so exporting `BIN` would not survive).
- **Default / absence:** unset — the operator surface is unchanged: `mischief`
  with no arguments prints usage and exits 2. A real verb is never rewritten.
- **Port purpose:** `MISCHIEF_QA_PORT` pins the probe's metrics port.
- **Who sets the port:** the caller of `scripts/bunker-qa-mischief.sh` may set
  it; otherwise the script scans ports 7670–7699 for a free port, falling back
  to 7699 if none is found.
- **Derived port settings:** unless independently set, `MISCHIEFD_METRICS_ADDR`
  defaults to `127.0.0.1:$MISCHIEF_QA_PORT` and `BUNKER_QA_UI_PORTS` defaults
  to `$MISCHIEF_QA_PORT 7661 9464`.
- **Honest grading:** the product surface is `GET /metrics` (Prometheus text)
  and `health.json` as a FILE, so the battery records the exact HTTP status it
  observes on the declared port (`/` answers 404 text/plain, `/metrics` 200
  text/plain) rather than asserting an HTML page that does not exist.

### MISCHIEFD_TEST_OWNER_CHILD_DIR — tests-only (not read by the shipped binary)

- **Purpose:** makes the daemon package's TEST binary behave as a real daemon
  process instead of a test run. When it is set on the test binary's
  environment, `TestMain` (`internal/daemon/owner_test.go`) intercepts the run
  before `m.Run` and instead serves the named directory exactly like `serve`
  does: ownership claim before the store, no metrics listener,
  `health.json` as the readiness surface the parent polls, exit on the
  parent's kill.
- **Why it exists:** the ownership guard is about PROCESSES — the pid in the
  refusal and in `health.json` must be a different process's. An in-process
  test cannot prove that (both daemons there share `os.Getpid()`), so the
  test execs the test binary itself (`exec.Command(os.Args[0])` with this env
  appended) and gets a second real pid to race against (MISCHIEF-DF-71 AC1:
  a second `serve` on an owned run dir is refused, naming the owning pid).
- **Who sets it:** only `internal/daemon`'s own tests. No shipped code path
  reads it, and it is never set on a production process.
- **Default / absence:** unset — the test binary then runs its test suite
  normally. A test binary started WITH this value never runs the tests; it
  serves the directory until killed.
- **Production boundary:** there is no operator knob here. Exporting it in a
  shell that also runs `mischief serve` has no effect on the shipped binary;
  exporting it in a shell that runs `go test ./internal/daemon/` turns every
  test-binary invocation in that run into a daemon child, which is exactly
  why the tests construct the child's env explicitly.

## Related variables (not mischief's, listed for completeness)

- `LD_PRELOAD` — the standard dynamic-loader variable; mischief sets it to
  the shim library path (found among standalone candidates or built into the
  run dir; no library + unbuilt = `capability_unavailable` refusal rather
  than an unfaulted run). Listed here because it travels in the same `Env()`
  block; mischief does not read it itself.
- `XDG_RUNTIME_DIR` — read by the reverter's probe (`systemdUserReachable`)
  to decide the detach shape; not written by mischief. A stale/wrong value
  skews the probe toward systemd-run and surfaces as `ErrNoOwner: systemd-run: …`
  on hosts where the dir exists but the manager is broken — pin with
  `MISCHIEF_REVERTER_DETACH_MODE=setsid`.

## Provenance

Source of truth for every claim above:
`internal/reverter/owner.go` (env constants, `defaultDetach`, `detachSystemdRun`,
`detachSetsid`, `ownerEnvPairs`, `ParseOwnerArgs`), `internal/backend_signal/rule.go`
(`Rule`, `ParseRule`, `WithBudget`, `Env`, `DeriveProofPath`),
`internal/backend_signal/shim.go` (`ArmShim`, `Prove`), and
`tools/shim-extracted.c` (shim constructor, budget/proof handling, match
logic). For the metrics variable: `internal/daemon/metrics.go`
(`MetricsAddrEnv`, `DefaultMetricsAddr`, `Metrics.Serve`) and
`cmd/mischief/main.go` (`metricsAddr`, the serve-side metrics goroutine).
For the test-only variable: `internal/daemon/owner_test.go` (`ownerTestChildEnv`,
`TestMain`, `runOwnerTestChild`).
