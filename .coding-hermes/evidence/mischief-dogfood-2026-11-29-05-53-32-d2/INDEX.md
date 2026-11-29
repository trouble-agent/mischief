# Evidence index — mischief dogfood delivery 2 (sanctioned profile leg)

Tick: `mischief-dogfood-2026-11-29-05-53-32` (delivery 2, re-fire provenance)
Date: 2026-11-29 (host-local -05; agent-side stamps UTC)
Product commit under test: `6417d15ab017e52d331c653f46b46547eb3c9bbb` (binary stamp `mischief 6417d15ab017`)
Record commit of delivery 1: `37cf249534f3267b46189e45b92b91ae6599ff17` (= HEAD at this delivery; origin parity 0/0)

## Surface

Ephemeral bunker agent `4e8b04d4` on `bunker-mvp` (Ubuntu 24.04, kernel 6.8.0-142,
`/usr/bin/cc` 13.3.0), spawned 2026-11-29T06:33Z ttl 1h, destroyed after the arms.
Transport: `bunker cp` (binary + driver scripts), `bunker deploy` (catalog/profiles,
catalog/faults), `bunker exec` (runs), `bunker pull --recursive` (evidence).
The scheduler host never carried a sanction marker (repo isolation contract,
docs/chaos/MSF-022/chaos-lane-prompt.txt); both arms ran agent-side.

## Files

- `dogfood-d2.sh` — driver staged locally, shipped by `bunker cp`, run by `bunker exec`
  (`/bin/sh <path>`). Arms A+B, timing, marker provisioning, evidence harvest.
- `dogfood-d2b.sh` — second timing arm (fresh target d2c), same transport.
- `SUMMARY.txt` — agent-side harvest: identity, both arms' rc + wall_ms, target
  file states, run-dir listing with full finding.json + profile.jsonl inline, marker text.
- `armA.out` (empty), `armA.err` — unsanctioned control: SPEC-13 `host_not_sanctioned`
  refusal naming host "bunker-mvp", nothing written. rc=2, wall 5 ms.
- `armB.out`, `armB.err` — sanctioned run: rc=0, wall 182 ms, human verdict line
  `profile run: passed — journal .../934afeaddf554a05/profile.jsonl`.
- `shim/finding.json` — the finding (schema mischief.finding/v1): outcome `passed`,
  run `934afeaddf554a05`, all three requirements met, S-004 landed (asked 32 got 16,
  attempts=2 payload=32), probe `payload-complete` passed (32/32 bytes on disk),
  detach control clean (no rule survives the child).
- `shim/profile.jsonl` — 9-event journal (run_planned → fault_armed → fault_landed →
  probe_sample → assertion_result → fault_reverted → finding → verdict → run_closed).
- `shim/libshortwrite.c`, `shim/writer.c`, `shim/shortwrite.counter` — the per-run
  LD_PRELOAD shim source, reference writer source, and shim counter file.

## Not committed / lost

- `shim/libshortwrite.so`, `shim/writer` (compiled binaries, 16 KB each) were pulled
  and verified but are build products — not committed.
- `armB2.out` / `armB2.err` (second timing arm) were NOT pulled before teardown; the
  agent was destroyed as planned. Surviving witness for arm B2 is the exec stdout line
  `armB2 rc=0 wall_ms=162` (quoted in the dogfood log entry). The first sanctioned run's
  full artifacts above carry the verdict evidence; arm B2 is a timing corroboration only.
- Agent /tmp targets (`mischief-profile-target-d2a/b/c`), marker, and run dir were
  destroyed with the agent; `bunker list --server bunker-mvp` re-listed without
  `4e8b04d4` and `bunker info 4e8b04d4` returned `not_found`.

## Digests

- armA.err sha256 `6e9741e6f7b8a035ed0fd9195738b4c422334e22dcc1373f0b982c3a01bc748d`
- armB.out sha256 `217456ff2af4426cc587fec7ad47ea61943dd9f20acd96dd5197c6931414fd1c`
- finding.json + profile.jsonl digests recorded at commit time (see git log message body).

## Transformations

None: files are byte-for-byte pulls, names unchanged. No path/host elision was needed
(agent host names and tailscale IPs in SUMMARY.txt are bunker-internal).
