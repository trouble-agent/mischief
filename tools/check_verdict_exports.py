#!/usr/bin/env python3
"""Verify the tracked GitReins verdict exports cited in the audits manifest."""

import json
import subprocess
import sys
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
MANIFEST = REPO / ".coding-hermes" / "audits" / "gitreins" / "cited-run-ids.txt"


def load_manifest(path):
    ids = []
    if not path.is_file():
        return None, f"manifest absent: {path}"
    for number, raw in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        parts = line.split("/")
        if len(parts) != 2 or not all(parts):
            return None, f"{path}:{number}: malformed cited id {line!r} (expected <date>/<run-id>)"
        ids.append(line)
    return ids, None


def check_entry(entry):
    """Return (reason, None) on failure or (None, verdict) on success."""
    date_dir, run_id = entry.split("/", 1)
    export_dir = REPO / ".coding-hermes" / "audits" / "gitreins" / date_dir / run_id
    verdict = export_dir / "verdict.json"
    sidecar = export_dir / "verdict.json.sha256"

    if not export_dir.is_dir():
        return f"missing export dir {export_dir}", None
    if not verdict.is_file():
        return f"missing export verdict.json {verdict}", None
    if not sidecar.is_file():
        return f"missing sha256 sidecar {sidecar}", None

    proc = subprocess.run(
        ["sha256sum", "-c", "verdict.json.sha256"],
        cwd=export_dir,
        capture_output=True,
        text=True,
    )
    if proc.returncode != 0:
        detail = (proc.stdout + proc.stderr).strip().splitlines()
        reason = detail[-1] if detail else f"sha256sum -c rc={proc.returncode}"
        return f"sha256sum -c failed: {reason}", None

    try:
        data = json.loads(verdict.read_text(encoding="utf-8"))
    except (OSError, UnicodeError, json.JSONDecodeError) as exc:
        return f"unreadable verdict.json: {exc}", None
    if not isinstance(data, dict):
        return "verdict.json is not a JSON object", None

    task_id = data.get("task_id")
    commit = data.get("commit")
    if not isinstance(task_id, str) or not task_id.strip():
        return "verdict.json .task_id empty or missing", None
    if not isinstance(commit, str) or not commit.strip():
        return "verdict.json .commit empty or missing", None
    if "/home/" in verdict.read_text(encoding="utf-8"):
        return "verdict.json contains absolute /home/ paths (redaction missing)", None
    if "/home/" in sidecar.read_text(encoding="utf-8"):
        return "sha256 sidecar contains absolute /home/ paths", None
    return None, {"task_id": task_id, "commit": commit}


def main():
    ids, err = load_manifest(MANIFEST)
    if err is not None:
        print(f"verdict exports: ERROR: {err}")
        return 2
    if not ids:
        print("verdict exports: manifest cites no run ids (nothing to check)")
        return 2 if not ids else 0

    failures = []
    verified = 0
    for entry in ids:
        reason, _ = check_entry(entry)
        if reason is not None:
            failures.append((entry, reason))
        else:
            verified += 1
            print(f"OK   {entry}")

    for entry, reason in failures:
        print(f"FAIL {entry}: {reason}")

    if failures:
        print(f"verdict exports: {len(failures)} failure(s) over {len(ids)} cited export(s)")
        return 2
    print(f"verdict exports: {verified}/{len(ids)} cited export(s) verified")
    return 0


if __name__ == "__main__":
    sys.exit(main())
