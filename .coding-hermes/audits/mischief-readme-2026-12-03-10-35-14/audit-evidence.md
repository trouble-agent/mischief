# mischief README health sweep — tick mischief-readme-2026-12-03-10-35-14

Audited tip: origin/main 099120de782617ba924edbe61abc58a2e05a3af5 (resolved via `git ls-remote --symref origin HEAD` -> refs/heads/main).
README blob: git blob 22a03bd3e60c0252b8103fc96ce430e6c2a47f75, content sha256 4dd6c0b755d4eb4d011c684beb234bd2039d6341ffdd0a3ec26e79eee458aa26 (444 lines).
Release boundary: newest tag v0.1.0 (annotated af9a38f, peel b123b4e, assets uploaded 2026-10-07). No CHANGELOG file.
Probe host: karaHermes-mde-7840hs (scheduler host). Fault-landing verbs NOT executed here per the SPEC-13 fleet isolation contract; their fail-closed refusal arms WERE executed.

## Command matrix (30 arms, all rc captured unpiped; full transcript: arms/transcript.txt)

Source-built binary (make bin at 099120d, toolchain go1.26.9 from module cache):
- bin/mischief version -> "mischief 099120de7826" rc=0 (README:222 promises short sha of HEAD) OK
- bin/mischief version --json -> {"version":"099120de7826","tool":"mischief"} rc=0 (README:223 exact shape) OK
- make toolchain-check rc=0; make artifact-check rc=0; make docs-check rc=0 (row-drift PASS 31 refs, gen-docs 0 stale, check_cli_table PASS 18 verb rows)
- bin/mischief doctor (checkout) rc=0, loads 19 primitives; --catalog-dir abs and rel both rc=0 (README:104-105) OK
- plan unsanctioned rc=2 host_not_sanctioned; MISCHIEF_SANCTION=1 plan ex-001 rc=0 preview (README:142) OK
- plan --journal-dir D rc=0 and D/plan.jsonl carries one run_planned record (README:128-133) OK
- selftest --all unsanctioned rc=2 host_not_sanctioned, nothing written (README:233) OK
- status fresh HOME rc=1 "state: absent", nothing written (README:111-120) OK for the TREE
- status --all fresh HOME rc=1 OK
- audit unprivileged rc=0 condition=not_installed (README:273) OK
- install --dry-run (unpriv + sudo -n) rc=0 3-action plan; uninstall --dry-run (sudo -n) rc=0 3-action plan (README:261-265) OK
- arm unsanctioned (README recipe order, scratch files created first) rc=2 host_not_sanctioned (README:347-349) OK
- profile run storage/short-write unsanctioned rc=2 host_not_sanctioned, /tmp/mischief-profile-target never created (README:48 refusal half) OK
- profile list --profiles-dir catalog/profiles rc=0, prints 9 ids (README:48) OK
- ex-002/ex-003/ex-004 sanctioned plan all rc=2 refused; ex-001 rc=0 -> "exactly one is plan-clean by default" (README:139) OK
- serve --dir <empty> starts, writes health.json+boot.json+reverter.jsonl, metrics on 127.0.0.1:9464 (README:321) OK (killed by timeout after 8s, rc=124 = probe artifact)
- toolchain resolution under env -u GOMODCACHE HOME=<fresh> rc=0, downloaded go1.26.9 into fresh GOMODCACHE (README:209-216 self-contained claim) OK

Release tarball stranger path (v0.1.0, fresh HOME):
- gh release download v0.1.0 rc=0; curl -sSIL amd64 URL -> 200 final release-assets URL OK
- grep amd64 checksums.txt | sha256sum -c - -> OK rc=0 (README:72) OK
- tar -xzf -> 4 files (mischief, libfault-anchored.so, LICENSE, README.md) (README:76-82) OK
- mkdir -p ~/.local/bin && install -m 0755 mischief ~/.local/bin/ rc=0 (README:87) OK
- mischief version -> "mischief v0.1.0" rc=0 (README:94) OK
- mischief doctor from /tmp -> rc=1 "catalog load FAILED: catalog/faults not found from cwd upward" (README:197-201) OK
- shim install line (README:194) rc=0, /tmp/mischief-shim/libfault-anchored.so mode 0755 OK

## FINDING (unfiled candidate — board write stood down, live foreman closeout)

### F1 (P4) — README Option A's documented fresh-host `mischief status` check is FALSE for the v0.1.0 release asset it installs

README.md:95 (Option A "supported immediate checks for a tarball-only install") promises:
  mischief status    # ... (on a fresh host: `state: absent`, exit 1 — nothing written)
and README.md:108-120 repeats the contract: prints exactly `run_dir: ...` / `state: absent`, exits 1, "having written nothing (no run dir, no boot id minted)".

Measured against the v0.1.0 asset Option A installs (mischief_v0.1.0_linux_amd64.tar.gz, sha256 verified against checksums.txt):
  $ HOME=<fresh> mischief status
  run_dir: <fresh>/.mischief/runs/default
  boot_id: 9493594f1b67aaaa
  holds: 0
  proofs: 0
  rc=0 — and it WROTE state: <fresh>/.mischief/runs/default/boot.json + reverter.jsonl created.
Control: `mischief version` on the same fresh HOME writes nothing (home3 probe: .mischief absent after version, present after status).
Control: the source-built binary at the audited tip on a fresh HOME prints `state: absent`, rc=1, writes nothing (arm src-status-home4).

The absent-state contract landed in d51d65e (2026-10-20, "msf-df-60: absent run dir is not a clean sweep", MISCHIEF-DF-60) and 733208e (MISCHIEF-DF-61) — 13 days AFTER the v0.1.0 tag (2026-10-07). The README documents tree behaviour against a release that predates it; a stranger following Option A verbatim gets exit 0 + a minted boot id where the doc promises exit 1 + nothing written.

Fix direction (either): (a) annotate the Option A check block that the `state: absent`/exit-1 contract lands post-v0.1.0 (name d51d65e or "v0.1.1+"), or (b) re-cut the release — the cut itself is owner-gated (RELEASE-013 pending, NO-CUT). The README-side annotation is dispatchable now.
Severity: P4 by the 2026-09-30 doc-severity ruling (documentation finding; not a destructive documented command). Not a re-raise of MISCHIEF-DF-62 (that row documented the NEW behaviour against the tree; this finding is the release-boundary mismatch the tree fix created against the still-published v0.1.0 asset).

Dedupe: searched all 286 board rows for state: absent / boot id / fresh host / release status premises — nearest rows MISCHIEF-DF-60/61/62 (complete, tree-side), RELEASE-013 (pending, owner-gated cut), MSF-033/DF-02 (complete, different premise). No live row covers the asset-vs-README mismatch.

## Freshness census (all accurate at 099120d)

- README.md:11 "~1,926 lines of Go" in internal/catalog -> measured 1,926 (find internal/catalog -name '*.go' | xargs wc -l). OK
- README.md:43 "104 primitives across 8 layers (P 14 · S 14 · R 12 · F 16 · N 18 · C 12 · I 14 · T 4) plus 9 simulated — 113 rows total" -> table-row census of docs/FAULT-CATALOG.md: P14 S14 R12 F16 N18 C12 I23 T4 = 113, I-layer 23 = 14 + 9 simulated. OK
- README.md:48 "9 shipped across 7 classes" profiles -> 9 yamls across auth/batch/database/linux/mobile/serverless/storage. OK
- README.md:53 "11 scheduler rows (live-verified 2026-11-26)" -> scheduler DB today: 11 rows (docs, dogfood, foreman, ops, perf, pm, qa, readme, releng, review, sync). OK
- README.md:351-368 legacy-vocabulary paragraph -> fix 5ec2dcf is an ancestor of origin/main (merge-base check). OK
- doctor loads 19 primitives from catalog/faults (19 yamls). OK

## Links / anchors / badges / backtick paths

- check-md-anchors.py README.md: anchors_checked=0 broken=0 rc=0.
- readme-link-check.py <tree>: 8 local links OK, 2 external (github.com/trouble-agent/mischief, /trouble) both 200. local_missing=0 external_non_200=0 rc=0.
- Backtick repo-path census (22 candidates): all resolve except `checksums.txt`, which is a release asset (verified present in the v0.1.0 release), not a repo path — not a defect.
- No badges in the README. No TOC; structure census flags all 9 H2s NO-TOC, which the checker itself classifies as parser artifact, not a finding.

## Reader-question structure

what it is (L25) / why (L14) / how to build (L206) / how to run (L57-204, 288-409) / how to test (L230 selftest, L237 make docs-check) / install+deploy (L57, L248) / limits (L149-154 rehearsal-only experiments, L47 detection axis NOT measured, verb-table v0.1 limits). Complete — no gap rows.

## Doc-severity re-triage census (2026-09-30 ruling)

Open doc-prefixed rows at the published tip: ZERO (all 14 README-* and 55 DOC-* rows are complete). Nothing to demote; the duty is satisfied by census, not skipped.

## UNVERIFIED (with reasons)

- Sanctioned fault-landing arms (selftest --all green path, arm->land->serve->revert loop, profile run green path, battery/sim/chaos, revert --retry, not_landed exit-3 grading): scheduler-host isolation contract (SPEC-13; MISCHIEF-DF-76-R1 defers exactly this to a scratch-host lane). Refusal halves verified instead.
- audit conditions manifest_only/ok/drift/unreadable: require a real privileged install on the shared host; only not_installed verified.
- shim .so runtime lookup claim (README:179-191): the install command verified; the "checks exactly one prebuilt location, else compiles" behaviour needs a sanctioned shim run.
- Tarball arm64 asset: URL pattern identical to amd64 (200 verified for amd64); arm64 binary not executed (wrong arch for this host).

## Board write boundary

filed_rows: 0 — STOOD DOWN. The canonical board went dirty mid-sweep with a live foreman closeout (events 647 task_completed MISCHIEF-OPS-003 10:42:05Z, 648 task_updated QA-MISCHIEF-008 in_progress 10:43:17Z, actor=foreman; tasks.jsonl mtime 10:43:17Z, static on a 45s re-probe but the writer's commit is imminent). Skill rule: dirty-and-moving permits no write, not even from a detached worktree. F1 is frozen here with its full evidence; the next readme tick (or a refire after the foreman pushes) files it from this artifact.

Local checkout note: HEAD 673de79 ("chore(MISCHIEF-OPS-003): ignore and archive tick-report artifacts") is one ahead of origin/main, unpushed, owned by the foreman's OPS-003 leg — left untouched.
