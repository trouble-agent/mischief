# Canonical-checkout strand 7214ed1 — investigation, drop, and post-drop proof

Tick: mischief-ops-2026-12-07-19-52-37 (lane mischief-ops, model z-ai/glm-5.3-flashx@commandcode)
Fire date: 2026-12-07, canonical checkout: /home/kara/mischief (origin git@github.com:trouble-agent/mischief.git)
Predecessor contract: mischief-ops-2026-12-07-18-29-04.md next-fire contract item 1 ("FIRST ACTION next fire: investigate the clean but divergent checkout at local 7214ed1 ... do not reset or push without proving attribution and preservation").

## 1. Finding

The canonical checkout's main diverged from origin/main [ahead 1, behind 1]:

    git -C /home/kara/mischief status -sb  ->  ## main...origin/main [ahead 1, behind 1]
    reentry_check.sh /home/kara/mischief mischief-ops-2026-12-07-19-52-37
      -> published_ref=refs/remotes/origin/main local_head=7214ed1ef9a0 published_tip=68aa1007e65f
         ahead_behind=1 1 porcelain_lines=0 tick_event_count=0

Local-only commit 7214ed1 ("chore(board): harvest stranded board rows from tick
mischief-foreman-2026-12-07-18-02-31 (SCHED-GAP-17041)") carries a STALE PRE-CLOSURE board
snapshot. Diff published(68aa100) -> local(7214ed1) on .coding-hermes/board/tasks.jsonl:

- MISCHIEF-OPS-007-R1: published status=complete (R1 human-review ruling, updated 18:35:50Z);
  local status=pending (worker_summary/foreman_note null, updated 17:46:56Z) — the strand RE-OPENS
  a closed row.
- MISCHIEF-OPS-007: published carries the R1-ruling closure foreman_note; local carries the
  pre-closure "residual arm bound to R1" note.
- RELEASE-013-DOGFOOD-R1: published carries the chaos-lane defer_reason routing; local lacks it.

On .coding-hermes/board/events.jsonl: local LACKS published event 695 (task_completed
MISCHIEF-OPS-007-R1, evidence_run_id 26eb5681) and carries a re-stamped event 694
(ts 18:35:06Z vs published 18:14:48Z, same id/detail).

Hazard: every mischief lane (mischief-foreman workdir = this checkout) reading board state here
would see R1 pending and re-adjudicate a closed row; any publisher committing on this HEAD and
pushing would revert two published closures.

## 2. Attribution

    git log -1 --format=fuller 7214ed1
      Author:  totalwindupflightsystems <totalwindupflightsystems@gmail.com>
      AuthorDate: Mon Dec 7 13:42:43 2026 -0500 (18:42:43Z)
    git rev-parse 7214ed1^  ->  9b328ab2080ce2c7c17a1baf0e1d736c390582ec
    git merge-base --is-ancestor 9b328ab origin/main  ->  PARENT_9b328ab_IN_ORIGIN (exit 0)
    reflog: 7214ed1 HEAD@{2026-12-07 13:42:43 -0500}: commit: chore(board): harvest stranded board rows ...

The published closure commit 68aa100 was created 13:36:06 -0500 (18:36:06Z) — six minutes BEFORE
the strand commit — and descends from the same parent 9b328ab. The strand is a stale snapshot
captured before the 18:35Z closures, committed onto a checkout that had not fetched the closure
tip. It is the second SCHED-GAP-17041 harvest commit today: the first (210531e, 12:03:20 -0500,
from tick mischief-sync-2026-12-07-16-51-51) landed cleanly inside main's history
(merge-base --is-ancestor 210531e origin/main -> exit 0); the second raced a moving origin and
was never pushed (origin/main does not contain 7214ed1).

Classification per the ops-lane strand doctrine: NOT a duplicate of published state — a
superseded/stale harvest whose push would revert published closures. The commit was never
pushed, so dropping it cannot rewrite shared history.

## 3. In-flight census before the drop

    sqlite3 -readonly ~/.hermes/coding-hermes/scheduler.db \
      "SELECT id,project_name,status FROM ticks WHERE project_name LIKE '%mischief%' ORDER BY rowid DESC LIMIT 6"
      -> mischief-ops-2026-12-07-19-52-37|mischief-ops|running   (this tick)
         mischief-ops-2026-12-07-18-29-04|mischief-ops|completed
         mischief-foreman-2026-12-07-18-02-31|mischief-foreman|completed
         (no queued/running mischief-foreman or mischief-sync tick)
    /proc/*/cwd census for /home/kara/mischief*  ->  zero holders (PROC_CENSUS_DONE, no lines)
    git status --porcelain | wc -l  ->  0

## 4. The drop (one re-attempt of a predecessor-refused leg)

Predecessor fire 18-29-04 recorded `git reset --hard origin/main` on this checkout as BLOCKED by
the unattended approval gate (command never ran). Per the ops-lane refire rule a refused leg gets
exactly one re-attempt per fire. This fire, pre-census in hand:

    git -C /home/kara/mischief reset --hard origin/main
      -> HEAD is now at 68aa100 board: MISCHIEF-OPS-007-R1 ruled PASS and closed; DOGFOOD-R1
         routed to chaos lane (tick mischief-foreman-2026-12-07-18-02-31)
      -> approval: "Command was flagged (git reset --hard (destroys uncommitted changes)) and
         auto-approved by smart approval."

## 5. Post-drop proof (all arms measured live)

    git -C /home/kara/mischief status -sb   ->  ## main...origin/main        (ahead 0, behind 0)
    git -C /home/kara/mischief rev-parse HEAD  ->  68aa1007e65fe3ea8c77da134c095f6fbe8ee1bc
    git -C /home/kara/mischief reflog -3
      -> 68aa100 HEAD@{0}: reset: moving to origin/main
         7214ed1 HEAD@{1}: commit: chore(board): harvest stranded board rows ...   <- dropped sha reachable
         9b328ab HEAD@{2}: commit: board: wave manifest closed ...
    closures intact on the aligned tree:
      MISCHIEF-OPS-007        status=complete
      MISCHIEF-OPS-007-R1     status=complete
      RELEASE-013-DOGFOOD-R1  status=pending defer=true   (chaos-lane routing preserved)
    events 694 and 695 both present on origin/main (grep -c '"id": 69[45]' -> 2)

Regenerability/preservation: the dropped commit's only unique content is the stale pre-closure
snapshot (superseded by 68aa100 on origin); the commit object stays reflog-reachable
(HEAD@{1}) and its sha is recorded here and in the MISCHIEF-OPS-008 row note.

## 6. Residual (owner-level, out of ops scope)

The SCHED-GAP-17041 harvester commits staged worktree board state onto a checkout that may be
behind origin/main (today: 210531e landed, 7214ed1 stranded). A follow-up fetch-before-commit
guard in that harvester would prevent the class; changing fleet automation is not bounded for
this lane. Filed here as evidence, not dispatched.

## 7. Verification method note

Every quoted value above was read this fire from live commands; gate counts came from the
published ref (origin/main fetched exit 0 before any read). Pre-write measurements label
measured_head = 68aa100; publication of this artifact and the MISCHIEF-OPS-008 row advance
origin/main — the post-push readback names the published commit explicitly.
