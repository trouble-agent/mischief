# MISCHIEF-DF-76-R1 — not_landed hold grade, end-to-end scratch-host proof

**Verdict: PASS** — a fault was armed against a live target on an ephemeral
bunker agent, `land` was never invoked, and the agent's own
`mischief status --all --json` readback graded the hold **not_landed** (hold
status `not_landed` + history proof `outcome: not_landed`), with the run-dir
journal (`reverter.jsonl`) captured sha256-verified. The agent was destroyed
and verified absent (TEARDOWN-GONE, zero residue). Zero main-host residue:
the scheduler host never ran `arm`, never wrote a sanction marker, and holds
no scratch dirs from this run.

- Date: 2026-12-06 (UTC)
- Repo: github.com/trouble-agent/mischief
- Worktree: `/home/kara/worktrees/mischief-MISCHIEF-DF-76-R1`, branch
  `wt/MISCHIEF-DF-76-R1`, frozen HEAD `fb3683ad8fbf`
- Ephemeral host: bunker server `bunker-mvp` (Tailscale 100.115.67.116:19090,
  ONLINE, Agents 4/50), agent `93021f94`, ttl 2h — destroyed after the run
- Driver: `df76r1-plane.sh` (scratch, not committed) — stage shape copied from
  `scripts/bunker-plane.sh` (build → preflight → spawn+exec-gate →
  ship+sha-verify → payload → collect → destroy+list-recheck → fold), with the
  payload replaced by the arm-never-land sequence
- Evidence JSONL (scratch, per-run): plane rows `build/preflight/spawn/ship/
  collect/destroy` all pass; `mischief plane fold` printed
  `PLANE pass at destroy` and exited 0

## 1. What was proven

Task MISCHIEF-DF-76-R1 asks for a not_landed hold grade end to end on a
scratch/ephemeral host. The contract (PROF-002, `internal/reverter/record.go`):
a hold that was armed but whose fault NEVER landed (no `landed` record in the
write-ahead journal) grades its revert proof `not_landed`, exit 3
(inconclusive) — never `reverted`, never `revert_failed`. This run exercised
that path live: arm → deliberate no-land → `revert --hold` →
`status --all --json` readback → journal capture.

The attempt path of the task was followed: `scripts/bunker-plane.sh` and
`docs/TEST-PLANE.md` were read first; bunker infra WAS reachable, so no
SKIPPED/probe record applies (the named-SKIP contract, AC 3/4, was not
triggered: preflight answered ONLINE on the first try and the spawn exec gate
passed on attempt 1).

## 2. Plane evidence rows (recorded by `mischief plane record`, decoded from
the JSONL `detail_b64`; raw rows live in the per-run scratch evidence file)

| ts (UTC) | step | status | detail |
|---|---|---|---|
| 05:36:58 | build | pass | CGO_ENABLED=0 linux/amd64 mischief fb3683ad8fbf: 12658853 bytes |
| 05:36:59 | preflight | pass | server bunker-mvp reachable: Agents: 4/50 |
| 05:37:24 | spawn | pass | agent 93021f94 on bunker-mvp (ttl 2h), exec gate passed |
| 05:37:32 | ship | pass | repo shipped (frozen HEAD=fb3683ad8fbf: 1618613B tar.gz, go.mod verified: SYNC-OK files=514) |
| 05:38:02 | ship | pass | binary shipped sha256-verified: 7ee12a8bc30d0f9b… |
| 05:38:08 | collect | pass | journal reverter.jsonl pulled sha256-verified: 2 lines (419067d91078ccc7…) |
| 05:38:37 | destroy | pass | TEARDOWN-GONE: agent 93021f94 destroyed and absent from the bunker-mvp list (zero residue) |

Fold verdict (real output, the fold's exit code was 0):

```
PLANE pass at destroy: TEARDOWN-GONE: agent 93021f94 destroyed and absent from the bunker-mvp list (zero residue)
```

Transparency note: four payload-internal legs (arm / armed-readback /
not-landed grade / final readback) could not ride `plane record` — the verb's
stage vocabulary is fixed (`preflight | build | spawn | ship | selftest |
collect | destroy`) and refused the custom step names (`plane record: unknown
stage "arm" (allowed: …)`). Those legs are graded below directly from the
agent's captured output; nothing was invented to fill the gap. Spawn output is
never quoted anywhere in this file (the connection bundle carries an API key).

## 3. The payload on the agent (real transcript; `/home/bunker-93021f94`)

Sanction marker (SPEC-13 production home — the EPHEMERAL AGENT, never the
scheduler host), then the live target file, then the write-ahead arm:

```
ARM_RC=0
ARM_OUT=armed f16c5071d233b9d0 fault=S-001 target=scratch:/home/bunker-93021f94/nl-target/fault-file ttl=2m0s dir=/home/bunker-93021f94/nl-run
write-ahead: inverse + check durable in the journal (SPEC-04); serve reverts at TTL; maximum overshoot after expiry=5s (HeartbeatInterval)
HOLD_ID=f16c5071d233b9d0
STATUS_ARMED_RC=0
```

Armed readback — `mischief status --all --json` while armed, BEFORE any land
attempt (hold live, expiry set, `history` empty):

```json
{
  "boot_id": "4ba391379b7d98cd",
  "holds": [
    {
      "hold_id": "f16c5071d233b9d0",
      "fault_id": "S-001",
      "target": "scratch:/home/bunker-93021f94/nl-target/fault-file",
      "status": "armed",
      "expiry": "2026-12-06T05:40:09Z",
      "stuck_at": null,
      "land_pid": 0,
      "own_pid": 0
    }
  ],
  "revert_failed_holds": [],
  "history": []
}
```

`land` was DELIBERATELY never invoked. The very next act was the revert, which
graded the never-landed hold per PROF-002 (exit 3 = inconclusive, by
contract):

```
REVERT_RC=3
```

`mischief revert --hold f16c5071d233b9d0` stdout:

```
not-reverted f16c5071d233b9d0 outcome=not_landed detail=fault never landed (no landed record in the write-ahead journal); cleanup inverse ran and the target was restored, but nothing was ever injected so this proves nothing about the target duration=0s
```

stderr:

```
revert: nothing to revert — the fault was never landed, so this proves nothing about the target
```

## 4. THE READBACK — `mischief status --all --json` (the not_landed grade)

```
STATUS_RC=0
```

```json
{
  "boot_id": "4ba391379b7d98cd",
  "holds": [
    {
      "hold_id": "f16c5071d233b9d0",
      "fault_id": "S-001",
      "target": "scratch:/home/bunker-93021f94/nl-target/fault-file",
      "status": "not_landed",
      "expiry": null,
      "stuck_at": null,
      "land_pid": 0,
      "own_pid": 2924197
    }
  ],
  "revert_failed_holds": [],
  "history": [
    {
      "hold_id": "f16c5071d233b9d0",
      "fault_id": "S-001",
      "target": "scratch:/home/bunker-93021f94/nl-target/fault-file",
      "outcome": "not_landed",
      "detail": "fault never landed (no landed record in the write-ahead journal); cleanup inverse ran and the target was restored, but nothing was ever injected so this proves nothing about the target",
      "duration_nanos": 101450,
      "role": "api",
      "pid": 2924197,
      "reason": "direct"
    }
  ]
}
```

Both halves of the grade are present: the hold row flips to
`"status": "not_landed"` and the proof history carries
`"outcome": "not_landed"` for the same hold id — the agent's own verdict, not
a host-side interpretation.

## 5. The journal (captured, sha256-verified)

`/home/bunker-93021f94/nl-run/reverter.jsonl` — exactly 2 lines: the write-ahead
arm record, then the revert_proof. Agent-side sha and the pulled copy agree:

```
JOURNAL_SHA256=419067d91078ccc7ec50c17ad9ca585135aa1824570f6517db00f482dbae5720
JOURNAL_LINES=2
```

```json
{"type":"arm","hold_id":"f16c5071d233b9d0","ts":1796535488,"boot_id":"4ba391379b7d98cd","payload":{"fault_id":"S-001","target":"scratch:/home/bunker-93021f94/nl-target/fault-file","inverse":{"kind":"restore-file","params":{"backup":"/home/bunker-93021f94/nl-target/fault-file.bak","path":"/home/bunker-93021f94/nl-target/fault-file"}},"check":{"kind":"file-matches-backup","params":{"backup":"/home/bunker-93021f94/nl-target/fault-file.bak","path":"/home/bunker-93021f94/nl-target/fault-file"}},"ttl":120000000000,"boot_id":"4ba391379b7d98cd","arm_pid":2924187}}
{"type":"revert_proof","hold_id":"f16c5071d233b9d0","ts":1796535488,"boot_id":"4ba391379b7d98cd","own_pid":2924197,"outcome":"not_landed","fields":{"detail":"fault never landed (no landed record in the write-ahead journal); cleanup inverse ran and the target was restored, but nothing was ever injected so this proves nothing about the target","duration_nanos":"101450","fault_id":"S-001","reason":"direct","role":"api","target":"scratch:/home/bunker-93021f94/nl-target/fault-file"}}
```

No `"type":"landed"` record exists anywhere in the journal — the write-ahead
proof that the fault was armed and NEVER landed, which is exactly what the
`not_landed` grade asserts.

## 6. Teardown verification (task step 4)

Driver stage (≤3 destroy attempts + list re-check, the plane's honesty bar):

```
TEARDOWN-GONE: agent 93021f94 destroyed and absent from the bunker-mvp list (zero residue)
```

Independent post-run re-check from this host:

```
2026-12-06T05:39:09Z   (timestamp of the re-check)
bunker list --server bunker-mvp | grep -c 93021f94  → 0 (absent)
bunker homes | grep 93021f94                        → no home residue named 93021f94
```

Main-host residue: the driver's mktemp workdir removed itself (trap),
`/tmp/df76r1-*` absent after the run, no sanction marker exists on the
scheduler host (`/home/kara/mischief-sanction` does not exist), and `arm` never
executed locally — the scheduler host is unsanctioned (`selftest_not_green`)
and stayed that way by design.

## 7. Exact commands

Pipeline (driver, run once in background; all stage timeouts bounded):

```
bash /home/kara/.hermes/cache/scratch/df76r1-notlanded/df76r1-plane.sh
```

Equivalent stage commands the driver executed:

```
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-X main.gitSha=$SHA" -o "$BIN" ./cmd/mischief   # in the worktree
bunker status --server bunker-mvp
bunker spawn --server bunker-mvp --ttl 2h
printf '%s' "$spawn_out" | mischief plane parse-agent-id
bunker exec --server bunker-mvp --timeout 60 "$id" -- true          # exec gate
git archive --format=tar.gz -o payload.tar.gz HEAD                  # frozen HEAD
bunker cp --server bunker-mvp payload.tar.gz 93021f94:/home/bunker-93021f94/payload.tar.gz
bunker cp --server bunker-mvp "$BIN" 93021f94:/home/bunker-93021f94/plane/mischief   # sha256-verified
bunker cp --server bunker-mvp remote.sh 93021f94:/home/bunker-93021f94/plane/remote.sh
bunker exec --server bunker-mvp --timeout 240 93021f94 -- sh /home/bunker-93021f94/plane/remote.sh
# remote.sh (on the agent): marker → arm S-001 (rc 0) → status --all --json (armed) →
#   NO land → revert --hold (rc 3, outcome=not_landed) → status --all --json (not_landed) →
#   base64-out reverter.jsonl
mischief plane record --file "$EVIDENCE" --step <stage> --status <pass|fail> --detail …
mischief plane fold --file "$EVIDENCE"                              # exit 0
bunker destroy 93021f94 --server bunker-mvp
bunker list --server bunker-mvp                                     # re-check: absent
```
