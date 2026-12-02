# MISCHIEF-OPS-002 — stale gitreins task registry reconcile

Tick: `mischief-ops-2026-12-02-20-28-14` (ops lane, mischief). Host-local `.gitreins`,
untracked and gitignored (`git ls-files .gitreins | wc -l` = 0), so this committed artifact
is the durable record.

## Premise re-measured live at selection

Base: `origin/main` = `521777c82405da28a510e42852ce55d40858a5bc` (fetch rc=0).
`gitreins --version` -> `gitreins 0.23.0`.

```
$ gitreins task list --status in_progress | grep -c '◐'
34
```

Cross-tab of all 34 in_progress task ids against the published board
(`git show origin/main:.coding-hermes/board/tasks.jsonl`):

```
$ awk -F'\t' '{print $2}' cross-tab.tsv | sort | uniq -c
     34 complete
$ # commit_hash distribution
OLDER 31   NONE 3 (MISCHIEF-DF-59-R2, MISCHIEF-DF-74, INT-CI-12)
```

34/34 stale: every one has a terminal (`complete`) board row and none binds the current
HEAD, which is exactly the class `gitreins task complete` refuses (GR-231: "board row
<id> references commit <sha> but this verdict graded <sha>"). Per AC2 the executable path is
board-witness-then-delete; `--force` was NOT used.

Pre-pass backup (regeneration/rollback source, outside the worktree):
`tasks.yaml` 69,448 bytes, sha256 `8a9a61f8edff17a3dc5e0ca5f063ba2d677a0d02a2f9e120f5beab1af4924743`,
plus `review-state.json`; copied to a host scratch dir before the first delete.

In-flight check before mutation: no `gitreins judge`/task process running; the only
gitreins-related processes are two long-lived MCP bridges (`gitreins_mcp/server.py`, started
2026-11-30), not task runs.

## Per-id disposition (34 rows)

| # | id | board status | board commit_hash | disposition | reason |
|---|----|--------------|-------------------|-------------|--------|
| 1 | MSF-026 | complete | `a071075dc23da4f7224bc112f0162f00bd5fabcd` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 2 | MSF-028 | complete | `a2bb3bac5989a941138f9eda69b372bc7b4561e9` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 3 | MISCHIEF-RV-1 | complete | `df6e412` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 4 | MISCHIEF-DF-53 | complete | `ee94fc5` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 5 | MISCHIEF-DF-63 | complete | `7634e75` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 6 | MISCHIEF-DF-24 | complete | `5c7fc532b81b9b60aa5bb1fadde0f47b8b7a8e50` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 7 | MISCHIEF-DF-66 | complete | `fffcba9` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 8 | MISCHIEF-DF-71 | complete | `dd93c46` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 9 | QA-MISCHIEF-FOREMAN-1 | complete | `3e9f4dd6966687f1bb64db085154de17a9f5484b` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 10 | MISCHIEF-DF-59-R2 | complete | `NONE` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 11 | MISCHIEF-DF-74 | complete | `NONE` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 12 | RELEASE-015 | complete | `be424200cc15143ff79a5f11d1052eeeb804715b` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 13 | DOC-24-R3 | complete | `3e9f4dd6966687f1bb64db085154de17a9f5484b` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 14 | PROF-030 | complete | `3e9f4dd6966687f1bb64db085154de17a9f5484b` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 15 | DOC-20-R2 | complete | `3e9f4dd6966687f1bb64db085154de17a9f5484b` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 16 | MISCHIEF-DF-59 | complete | `e5054be0185b48f60eb1966aea763c880d21da6a` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 17 | PROF-031 | complete | `e5054be0185b48f60eb1966aea763c880d21da6a` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 18 | PROF-040 | complete | `e5054be0185b48f60eb1966aea763c880d21da6a` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 19 | DOC-37 | complete | `e5054be0185b48f60eb1966aea763c880d21da6a` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 20 | PROF-012 | complete | `ccafcc5c8afd8346c892f3d62be54318a862d206` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 21 | PROF-013 | complete | `bd0e7948fd3eea806711df9601abf49808b9b9e9` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 22 | PROF-013-FIXUP | complete | `c3f89281f0c41ffea698611e0b791f10ca403e5d` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 23 | DOC-041 | complete | `0a7a3a96f9d27f6b433557d7cffacb268ded3951` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 24 | DOC-042 | complete | `c9b3b55847c4e00836ff3b2be6db8bf6eed0a482` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 25 | DOC-043 | complete | `ef7d3a2c00bc2102eb8e97f6f1b48da87ea1edac` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 26 | DOC-044 | complete | `2c034e97135d7724603b4a5ea51a49b58c560412` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 27 | DOC-045 | complete | `6b2f405b9b728335a6e9d3de532b1bc590f8a342` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 28 | README-13 | complete | `1cd203fbd5112af382b2d0a9b1453bdb4c414525` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 29 | PROF-020 | complete | `1cd203fbd5112af382b2d0a9b1453bdb4c414525` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 30 | MISCHIEF-RV-005 | complete | `76b61fd99b822f3feb7b64a755d6ff1292062e58` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 31 | DOC-16-R2 | complete | `76b61fd99b822f3feb7b64a755d6ff1292062e58` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 32 | QA-MISCHIEF-009 | complete | `953867cf1185152db184ebaedf4ddb06eb0ab141` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 33 | PROF-021 | complete | `a1129b75147e32cb1c73947ac3c78793ec99e814` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |
| 34 | INT-CI-12 | complete | `NONE` | reconciled-delete | board row terminal at its own commit; gitreins closeout cannot bind HEAD (GR-231); board row retained as witness |

Reconciled rows: **34** of **34** pre-pass in_progress count.

## Delete outputs (verbatim)

```
$ gitreins task delete MSF-026
Deleted: MSF-026

$ gitreins task delete MSF-028
Deleted: MSF-028

$ gitreins task delete MISCHIEF-RV-1
Deleted: MISCHIEF-RV-1

$ gitreins task delete MISCHIEF-DF-53
Deleted: MISCHIEF-DF-53

$ gitreins task delete MISCHIEF-DF-63
Deleted: MISCHIEF-DF-63

$ gitreins task delete MISCHIEF-DF-24
Deleted: MISCHIEF-DF-24

$ gitreins task delete MISCHIEF-DF-66
Deleted: MISCHIEF-DF-66

$ gitreins task delete MISCHIEF-DF-71
Deleted: MISCHIEF-DF-71

$ gitreins task delete QA-MISCHIEF-FOREMAN-1
Deleted: QA-MISCHIEF-FOREMAN-1

$ gitreins task delete MISCHIEF-DF-59-R2
Deleted: MISCHIEF-DF-59-R2

$ gitreins task delete MISCHIEF-DF-74
Deleted: MISCHIEF-DF-74

$ gitreins task delete RELEASE-015
Deleted: RELEASE-015

$ gitreins task delete DOC-24-R3
Deleted: DOC-24-R3

$ gitreins task delete PROF-030
Deleted: PROF-030

$ gitreins task delete DOC-20-R2
Deleted: DOC-20-R2

$ gitreins task delete MISCHIEF-DF-59
Deleted: MISCHIEF-DF-59

$ gitreins task delete PROF-031
Deleted: PROF-031

$ gitreins task delete PROF-040
Deleted: PROF-040

$ gitreins task delete DOC-37
Deleted: DOC-37

$ gitreins task delete PROF-012
Deleted: PROF-012

$ gitreins task delete PROF-013
Deleted: PROF-013

$ gitreins task delete PROF-013-FIXUP
Deleted: PROF-013-FIXUP

$ gitreins task delete DOC-041
Deleted: DOC-041

$ gitreins task delete DOC-042
Deleted: DOC-042

$ gitreins task delete DOC-043
Deleted: DOC-043

$ gitreins task delete DOC-044
Deleted: DOC-044

$ gitreins task delete DOC-045
Deleted: DOC-045

$ gitreins task delete README-13
Deleted: README-13

$ gitreins task delete PROF-020
Deleted: PROF-020

$ gitreins task delete MISCHIEF-RV-005
Deleted: MISCHIEF-RV-005

$ gitreins task delete DOC-16-R2
Deleted: DOC-16-R2

$ gitreins task delete QA-MISCHIEF-009
Deleted: QA-MISCHIEF-009

$ gitreins task delete PROF-021
Deleted: PROF-021

$ gitreins task delete INT-CI-12
Deleted: INT-CI-12

```

## Post-pass verification

```
$ gitreins task list --status in_progress | grep -c '◐'
0
$ grep -c '^- id:' .gitreins/tasks.yaml
119   # 118 complete + 1 pending; 153 - 34 deleted
$ grep -c 'rc=0' delete-log
34    # 34/34 rc=0, zero refusals, zero failures
$ boardctl validate -C /home/kara/mischief
RESULT: OK (269 warning(s), pre-existing legacy event-id shapes)
```

Board id set unchanged: no write touched `.coding-hermes/board/tasks.jsonl`; the post-pass
`git -C /home/kara/mischief status -sb` shows the board files unmodified. AC3's target
(`in_progress` count == number of board rows pending/in_progress/review) is met: 0 == 0.

## Residuals

- `.gitreins` is host-local and untracked, so this artifact is the only durable record of
  the 34 deleted ids; the board rows themselves carry the work history.
- Two long-lived `gitreins_mcp/server.py` bridges (pids 1989361, 1992461, up since
  2026-11-30) predate this pass; the post-pass counts above were read from the CLI after
  the deletes, so they reflect disk state, not bridge memory.
