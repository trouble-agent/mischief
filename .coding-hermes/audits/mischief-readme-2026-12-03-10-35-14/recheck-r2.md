# Recheck R2 — tick mischief-readme-2026-12-03-10-35-14 (second delivery)

The first delivery of this tick (2026-12-03T10:53Z, tip 099120de782617ba924edbe61abc58a2e05a3af5)
verified 30 command arms and froze finding F1 in `audit-evidence.md` (this directory, verbatim copy,
sha256 b21f407dab6b89dbce35113483367fc0dd71c07b4c0ba61d89e79d8b10902361) but stood the board write
down for a live foreman closeout. This second delivery re-verified the premise at the moved tip and
files it as README-14.

## Tip movement since the first delivery

- Published tip at recheck: d7e50e67c811ad79db24b47e4c6bc35033ed7172 (`git ls-remote origin main`).
- 099120d..d7e50e6 = 4 commits: 5b8f649 (board harvest), 20d343a (QA-MISCHIEF-008 port fix),
  5177ddf (docs-tick board harvest), d7e50e6 (foreman closeout). None touches README.md
  (`git diff 099120d..d7e50e6 --stat -- README.md` empty) or the status/run-dir code path
  (`-- cmd/ internal/` shows only qa_serve additions: qa_serve.go, qa_serve_test.go, main.go +12).

## Premise re-verified at d7e50e6 (fresh arms, this fire, 2026-12-03 ~10:58-11:00Z)

- README blob identity: `git cat-file -p origin/main:README.md | sha256sum` =
  4dd6c0b755d4eb4d011c684beb234bd2039d6341ffdd0a3ec26e79eee458aa26 — identical to the first
  delivery's reading. Contract lines 95 and 108-120 present verbatim.
- Release boundary: `git tag -l 'v*' --sort=-creatordate` -> v0.1.0 is the newest tag.
  `git merge-base --is-ancestor d51d65e v0.1.0` -> rc=1 (NOT in the tag);
  `git merge-base --is-ancestor d51d65e origin/main` -> rc=0.
  d51d65e = 2026-10-20 "msf-df-60: absent run dir is not a clean sweep. Addresses MISCHIEF-DF-60."
- Asset identity: sha256(mischief_v0.1.0_linux_amd64.tar.gz) =
  f07e790582e7d9fc8abaed3d9ffecf868439580a5d1c86ac60e184143b801a32 == checksums.txt line.
  Extracted `mischief` binary sha256 = bce853a7e411f18b45ccb2ef7819147fbe497f719b3e6ca3ce24b7bf3061a63d.
- FRESH ARM — fresh-HOME status on the v0.1.0 asset:

  ```
  $ HOME=<fresh scratch> ./mischief status
  run_dir: <fresh>/.mischief/runs/default
  boot_id: da12d57681ced6c7
  holds: 0
  proofs: 0
  rc=0
  ```

  State written under the fresh HOME: `.mischief/runs/default/boot.json` and
  `.mischief/runs/default/reverter.jsonl` (find listing captured in the fire dir).
  This falsifies README.md:95 and README.md:108-120 ("`state: absent`, exit 1 — nothing written",
  "no run dir, no boot id minted") for the v0.1.0 asset that Option A installs.

## Board write boundary resolved

The first delivery stood down: events 647/648 (actor=foreman) landed mid-sweep, dirty-and-moving.
This fire re-probed before writing: event trail static at id 651 (2026-12-03T10:57:05Z) for 3.5+
minutes, `git status --porcelain` empty, HEAD == origin/main == d7e50e6. Filed from a clean
published-tip worktree (fire-2026-12-03-10-35-r2/wt).

## Dedupe re-run at d7e50e6

12 rows match the state:absent / boot-id premise family (DF-05, DF-06, MISCHIEF-DF-32, -DF-53,
-DF-54-R2, -DF-60, -DF-61, -DF-62, -DF-63, -DF-71, DOC-29, DOC-34-R2) — all complete. Nearest,
MISCHIEF-DF-62, documented the NEW behaviour against the tree; this finding is the release-boundary
mismatch the tree fix created against the still-published v0.1.0 asset. RELEASE-013 (pending,
owner-gated NO-CUT) is context, not coverage. No live row covers the asset-vs-README mismatch.
