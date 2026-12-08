# MISCHIEF-OPS-009 — repo-declared serve-surface probe: shipped + live-proven

Tick: mischief-ops-2026-12-08-01-49-43 (mischief-ops lane, single-fire)
measured_head: 3b4940e (origin/main == HEAD, clean, aligned pre-work)
Delivered: `scripts/qa-ui-probe.sh` (new, executable) + `docs/OPERATIONS.md` ("Serve-surface probe contract (MISCHIEF-OPS-009)" section).

## What the script is

The repo-declared, product-aware probe for mischief's ONLY HTTP surface: the loopback Prometheus
metrics listener (internal/daemon/metrics.go:38 DefaultMetricsAddr 127.0.0.1:9464, text/plain;
health.json is a file, not an endpoint). Contract is deliberately `HTTP 200` + non-empty
`text/plain` body — the script never requests text/html, so the ui-probe cell's
"accepts only 200 text/html" grading (bunker-qa.sh:4988-5009, fixture finding 2026-12-07) stops
being the only way mischief's serve surface can be exercised in QA.

## AC-1 positive arm — measured live, exit 0

Command: `bash scripts/qa-ui-probe.sh` (workdir /home/kara/mischief; first run built
bin/mischief via the documented `make bin` because no binary existed — build leg itself proven).

```
qa-ui-probe: serve command: MISCHIEFD_METRICS_ADDR=127.0.0.1:9464 /home/kara/mischief/bin/mischief serve --dir /mnt/ssd/tmp/qa-ui-probe.5puGNHun
qa-ui-probe: polling: http://127.0.0.1:9464/metrics (timeout 30s)
qa-ui-probe: url=http://127.0.0.1:9464/metrics
qa-ui-probe: http_status=200 content_type=text/plain; version=0.0.4; charset=utf-8 body_bytes=1887
qa-ui-probe: first_metrics_line: mischiefd_up 1
qa-ui-probe: result: HIT — the serve surface answers 200 text/plain with a non-empty body (contract met)
PROBE_EXIT=0
```

Second full run (binary already built, deterministic): identical HIT, PROBE_EXIT=0.
Post-run hygiene: `pgrep -x mischief -a` → no matches (serve SIGTERM'd by the EXIT trap);
scratch dir removed (`ls` → No such file or directory).
Pre-run collision check: `ss -ltnp` showed NO listener on 127.0.0.1:9464 — the positive arm ran
on the documented default, literally as the AC names it.

## AC-1/AC-3 negative arm — closed port, bounded, refusal named, exit 2

Command: `QA_UI_PROBE_URL=http://127.0.0.1:9464/metrics bash scripts/qa-ui-probe.sh`
(port closed — the preceding full run's serve was reaped by its cleanup trap; no mischiefd alive
between runs, proven as above).

```
qa-ui-probe: mode=probe-only url=http://127.0.0.1:9464/metrics
qa-ui-probe: refusal: no listener answered HTTP 200 on http://127.0.0.1:9464/metrics within 30s (last observed: curl-error, transport error class: connection refused/no HTTP surface — bounded, not a hang)
PROBE_EXIT=2
```

Bounded (30 s wall), refusal named, exit 2 as contracted. Preserved verbatim for the grader.

## AC-2 regression posture — post-change, all green

Baseline (pre-change HEAD 3b4940e, clean) and post-change both run; each command verbatim:

- `env -u GOTMPDIR go build ./...` → exit 0 (baseline and post-change)
- `env -u GOTMPDIR go vet ./...` → exit 0 (baseline and post-change)
- `python3 tools/gen-docs.py --check` → `OK — 0 stale twin(s)` — note: OPERATIONS.md has no HTML
  twin in the tree (only EXPERIMENTS/FAULT-CATALOG/SPEC-PLAN do) and gen-docs.py only refreshes
  existing twins, so the section is correctly untracked by the twin gate.
- `python3 tools/check_cli_table.py` → `cli-table: PASS — 24 command(s), 0 mismatch(es), 0 warning(s)`
  (baseline and post-change; a bare invocation from a non-root cwd is a cwd artifact, not a gate)

## AC-3 contract honesty

The script polls a plain `curl` GET of `/metrics`; the only content-type it grades is
`text/plain`; the words text/html appear in the script only in comments describing the harness's
broken assumption. The negative arm was proven ONCE (above) with graded output preserved.

## Harness-side structural context (unchanged, for the record)

- /home/kara/.hermes/scripts/bunker-qa.sh:4988-5009 accepts only "200 text/html" on
  $BUNKER_QA_UI_PORTS (default "3000 5173 8000 8080 8081") — outside this repo's charter
  (bunker-qa harness owner owns it). With this script shipped, the harness owner can call
  scripts/qa-ui-probe.sh or honor a probe-URL/content-type knob; until then the ui-probe cell
  stays structurally UNVERIFIED for mischief — an honest named state, unchanged by this row.
- Port-safety design inside the script: when the default 9464 is occupied, the script allocates a
  free port (7670..7699) and serves+polls THAT addr, printing a note — an occupied default would
  otherwise grade a FOREIGN daemon as ours, because a metrics bind failure inside `mischief serve`
  is deliberately non-fatal (cmd/mischief/main.go:631-641).
- scripts/bunker-qa-mischief.sh (existing wrapper, QA-MISCHIEF-008 lineage) was NOT modified.
