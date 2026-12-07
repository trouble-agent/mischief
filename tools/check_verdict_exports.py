#!/usr/bin/env python3
"""Verify RELEASE-013-cited GitReins verdicts have tracked redacted exports.

Every GitReins run id cited as release-gating in the RELEASE-013 board row
(detail.gitreins or foreman_note) must have a tracked export at
.coding-hermes/audits/gitreins/<date>/<run-id>/verdict.json whose sha256
sidecar matches, whose task_id/commit fields are present, and which
contains zero absolute home paths.

Exits 2 when any cited run id lacks an export or an export fails
self-consistency; exit 0 proves the verdict store is no longer host-local
for the release gate.
"""

import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
BOARD = REPO / ".coding-hermes" / "board" / "tasks.jsonl"
EXPORTS = REPO / ".coding-hermes" / "audits" / "gitreins"
RELEASE_ROW = "RELEASE-013"


def _citation_text(value, *, json_encoded=False):
    """Yield citation-bearing strings from any JSON value shape."""
    if isinstance(value, str):
        if not json_encoded:
            yield value
            return
        try:
            parsed = json.loads(value)
        except json.JSONDecodeError:
            yield value
        else:
            yield from _citation_text(parsed)
    elif isinstance(value, dict):
        for nested in value.values():
            yield from _citation_text(nested)
    elif isinstance(value, list):
        for nested in value:
            yield from _citation_text(nested)


def release_row_blob():
    blob_parts = []
    with BOARD.open(encoding="utf-8") as fh:
        for number, line in enumerate(fh, 1):
            if not line.strip():
                continue
            row = json.loads(line)
            if row.get("id") != RELEASE_ROW:
                continue
            blob_parts.append(f"line {number} keys={sorted(row)}")
            for field in ("detail", "foreman_note", "reasoning"):
                blob_parts.extend(
                    _citation_text(row.get(field), json_encoded=field == "detail")
                )
    if not blob_parts:
        raise SystemExit(f"check_verdict_exports: {RELEASE_ROW} not found in {BOARD}")
    return "\n".join(blob_parts)


def cited_runs(blob):
    """Return {run_id: date_or_None} cited as release-gating."""
    cited = {}
    for match in re.finditer(r"history/(\d{4}-\d{2}-\d{2})/([0-9a-f]{6,64})", blob):
        date, run = match.group(1), match.group(2)
        cited.setdefault(run, date)
    # "verdicts 38d548f2/9a0c5f44" — run ids without a date
    for match in re.finditer(r"\bverdicts\s+([0-9a-f]{8}(?:/[0-9a-f]{8})+)", blob):
        for run in match.group(1).split("/"):
            cited.setdefault(run, None)
    return cited


def is_tracked(path):
    rel = path.relative_to(REPO)
    result = subprocess.run(
        ["git", "ls-files", "--error-unmatch", str(rel)],
        cwd=REPO, capture_output=True, text=True,
    )
    return result.returncode == 0


def main():
    blob = release_row_blob()
    cited = cited_runs(blob)
    if not cited:
        print("check_verdict_exports: no run ids cited in the release row", file=sys.stderr)
        return 2

    failures = []
    for run, date in sorted(cited.items()):
        if date is not None:
            candidates = [EXPORTS / date / run / "verdict.json"]
        else:
            candidates = sorted(EXPORTS.glob(f"*/{run}/verdict.json"))
        candidates = [c for c in candidates if c.exists()]
        if not candidates:
            failures.append(f"{run}: no tracked export under {EXPORTS}")
            continue
        if len(candidates) > 1:
            failures.append(f"{run}: ambiguous export {candidates}")
            continue
        verdict = candidates[0]
        if not is_tracked(verdict):
            failures.append(f"{run}: {verdict} exists but is not git-tracked")
            continue
        try:
            verdict_data = json.loads(verdict.read_text(encoding="utf-8"))
        except json.JSONDecodeError as exc:
            failures.append(f"{run}: {verdict} is not valid JSON: {exc}")
            continue
        for field in ("task_id", "commit"):
            value = verdict_data.get(field)
            if not isinstance(value, str) or not value:
                failures.append(f"{run}: {verdict} missing string field {field}")
        if b"/home/" in verdict.read_bytes():
            failures.append(f"{run}: {verdict} still contains absolute home paths")
        sidecar = verdict.with_suffix(".json.sha256")
        if not sidecar.exists() or not is_tracked(sidecar):
            failures.append(f"{run}: missing or untracked sha256 sidecar {sidecar}")
            continue
        digest = hashlib.sha256(verdict.read_bytes()).hexdigest()
        expected = sidecar.read_text(encoding="utf-8").split()[0]
        if digest != expected:
            failures.append(
                f"{run}: sha256 sidecar mismatch ({expected} recorded, actual {digest})"
            )

    cited_line = ", ".join(f"{run}({date or 'any-date'})" for run, date in sorted(cited.items()))
    if failures:
        print(f"check_verdict_exports: cited runs: {cited_line}")
        for failure in failures:
            print(f"  FAIL {failure}", file=sys.stderr)
        print(f"check_verdict_exports: {len(failures)} failure(s)", file=sys.stderr)
        return 2

    print(f"check_verdict_exports: OK — cited runs: {cited_line}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
