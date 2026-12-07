#!/usr/bin/env python3
"""Compare non-terminal GitReins tasks with their board rows."""

import argparse
import json
import sys
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parents[1]
REGISTRY = REPO / ".gitreins" / "tasks.yaml"
BOARD = REPO / ".coding-hermes" / "board" / "tasks.jsonl"
NON_TERMINAL = {"pending", "in_progress"}
TERMINAL = {"complete", "closed"}


def load_registry(path):
    with path.open(encoding="utf-8") as fh:
        data = yaml.safe_load(fh)
    if not isinstance(data, dict) or not isinstance(data.get("tasks"), list):
        raise ValueError(f"{path}: expected a tasks list")
    tasks = data["tasks"]
    for task in tasks:
        if not isinstance(task, dict) or not isinstance(task.get("id"), str) or not isinstance(task.get("status"), str):
            raise ValueError(f"{path}: task missing string id or status")
    return tasks


def load_board(path):
    statuses = {}
    with path.open(encoding="utf-8") as fh:
        for number, line in enumerate(fh, 1):
            if not line.strip():
                continue
            row = json.loads(line)
            if not isinstance(row, dict) or not isinstance(row.get("id"), str) or not isinstance(row.get("status"), str):
                raise ValueError(f"{path}:{number}: row missing string id or status")
            if row["id"] in statuses and statuses[row["id"]] != row["status"]:
                raise ValueError(f"{path}:{number}: conflicting statuses for {row['id']}")
            statuses[row["id"]] = row["status"]
    return statuses


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--registry", type=Path, default=REGISTRY)
    parser.add_argument("--board", type=Path, default=BOARD)
    args = parser.parse_args()
    try:
        if not args.registry.exists():
            print("registry census: registry absent (untracked .gitreins); nothing to compare")
            return 0
        tasks = load_registry(args.registry)
        statuses = load_board(args.board)
    except (OSError, UnicodeError, ValueError, yaml.YAMLError) as exc:
        print(f"registry census: ERROR: {exc}", file=sys.stderr)
        return 2

    active = [task for task in tasks if task["status"] in NON_TERMINAL]
    mismatches = 0
    for task in active:
        board_status = statuses.get(task["id"], "absent-from-board")
        if board_status in TERMINAL or task["id"] not in statuses:
            print(f"DRIFT: {task['id']} registry status={task['status']} board status={board_status}")
            mismatches += 1
    if not mismatches:
        print(f"registry census: 0 mismatches over {len(active)} non-terminal task(s)")
    return 2 if mismatches else 0


if __name__ == "__main__":
    sys.exit(main())
