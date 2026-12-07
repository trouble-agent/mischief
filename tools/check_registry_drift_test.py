#!/usr/bin/env python3
"""Command-level tests for the registry terminality census."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
CENSUS = REPO / "tools" / "check_registry_drift.py"


class RegistryDriftTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.registry = Path(self.tmp.name) / "tasks.yaml"
        self.board = Path(self.tmp.name) / "tasks.jsonl"
        self.registry.write_text("tasks:\n- id: TEST-1\n  status: in_progress\n")
        self.board.write_text(json.dumps({"id": "TEST-1", "status": "review"}) + "\n")

    def run_census(self):
        return subprocess.run(
            [sys.executable, str(CENSUS), "--registry", str(self.registry),
             "--board", str(self.board)], text=True, capture_output=True
        )

    def test_terminal_board_row_is_drift(self):
        self.board.write_text(json.dumps({"id": "TEST-1", "status": "complete"}) + "\n")
        result = self.run_census()
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn("DRIFT: TEST-1 registry status=in_progress board status=complete", result.stdout)

    def test_nonterminal_board_row_is_clean(self):
        result = self.run_census()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("0 mismatches over 1 non-terminal task(s)", result.stdout)

    def test_absent_board_row_is_drift(self):
        self.board.write_text("")
        result = self.run_census()
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn("board status=absent-from-board", result.stdout)

    def test_pending_closed_and_terminal_registry_ignored(self):
        self.registry.write_text("tasks:\n- id: A\n  status: pending\n- id: B\n  status: complete\n")
        self.board.write_text(json.dumps({"id": "A", "status": "closed"}) + "\n")
        result = self.run_census()
        self.assertEqual(result.returncode, 2, result.stderr)
        self.assertIn("DRIFT: A registry status=pending board status=closed", result.stdout)
        self.assertNotIn("DRIFT: B", result.stdout)

    def test_unreadable_and_malformed_inputs_fail_closed(self):
        # An absent registry is now tolerated (rc=0) — see
        # test_absent_registry_is_not_drift. An unreadable one is still an
        # error: make the registry path hold a directory so the open fails.
        self.registry.unlink()
        self.registry.mkdir()
        result = self.run_census()
        self.assertEqual(result.returncode, 2)
        self.assertIn("ERROR", result.stderr)
        self.registry.rmdir()
        self.registry.write_text("tasks: [\n")
        result = self.run_census()
        self.assertEqual(result.returncode, 2)
        self.assertIn("ERROR", result.stderr)
        self.registry.write_text("tasks: []\n")
        self.board.write_text("not json\n")
        result = self.run_census()
        self.assertEqual(result.returncode, 2)
        self.assertIn("ERROR", result.stderr)

    def test_absent_registry_is_not_drift(self):
        self.registry.unlink()
        result = self.run_census()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(
            "registry census: registry absent (untracked .gitreins); nothing to compare",
            result.stdout,
        )


if __name__ == "__main__":
    unittest.main()
