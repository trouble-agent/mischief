# QA-MISCHIEF-008-R1 disposition — 2026-12-03

Tick: mischief-foreman-2026-12-03-11-25-49
Required tested contract: >= de502ee2223eab0f14ba8b1df1df50ff92a30692
Current product HEAD: 860301921d93fb4b598bf28cfb3d5dd7db7d3620

## Outcome: NAMED SKIP — no fresh JIT-agent battery executed

`bunker status` reports bunker-las-03 ONLINE (0/8 agents). Capacity exists.
The battery could not be launched from this unattended surface:

```
$ /home/kara/.hermes/scripts/bunker-qa.sh --help
Blocked: the lifecycle guard could not scan this command or referenced script:
the scan budget was exhausted (remote reads at depth 1). Nothing in the command
is known to contain a gateway lifecycle command, but a script the command
executes must be scannable (a regular text file under 1 MiB) before it can run
inside the gateway process.
```

The documented wrapper `scripts/bunker-qa-mischief.sh` execs that same 429,057
byte harness, so its launch is blocked by the same consent guard. The guard is a
safety boundary; this tick did not copy the harness elsewhere, reimplement it,
or run product tests locally to manufacture a pass. Running the battery on the
scheduler host is explicitly forbidden by the row and by the harness safety
gate.

## What is known from existing evidence (not a substitute for R1)

The 2026-12-02 full battery is durable at
`/home/kara/.hermes/qa/evidence/mischief/qa-20261202T102703Z/evidence.jsonl`
and its harvest:
`/home/kara/.hermes/qa/mischief-qa-2026-12-02-10-06-16-harvest/`.
It tested af4a0e292aa65cee8a2f037bfc8aa2c827811f2e, which predates de502ee.
Its ui-probe cell is the old defect:
`ui-probe INFO go-native start command is not a long-running server ...`.
That evidence therefore cannot close this residual row. It is cited only as
the last full-battery baseline, not as fresh proof of the contract.

## Row disposition

R1 is closed as a named SKIP, not a PASS. The parent QA-MISCHIEF-008 remains in
review; no product defect is filed from this skip. The blocking cause is the
unattended-surface consent guard around the documented harness, not a bunker
capacity shortage and not a product failure.
