#!/usr/bin/env python3
"""Regression tests for RELEASE-013 citation extraction and export checks."""

import copy
import importlib.util
import io
import json
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]


def load_checker():
    spec = importlib.util.spec_from_file_location(
        "check_verdict_exports", REPO / "tools" / "check_verdict_exports.py"
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


checker = load_checker()
REAL_BOARD = checker.BOARD


class VerdictExportTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.board = Path(self.tmp.name) / "tasks.jsonl"
        self.addCleanup(setattr, checker, "BOARD", checker.BOARD)
        self.addCleanup(setattr, checker, "EXPORTS", checker.EXPORTS)
        checker.BOARD = self.board

    def use_board(self, rows):
        if isinstance(rows, dict):
            rows = [rows]
        self.board.write_text(
            "".join(json.dumps(row) + "\n" for row in rows), encoding="utf-8"
        )

    def run_main(self):
        stdout = io.StringIO()
        stderr = io.StringIO()
        with redirect_stdout(stdout), redirect_stderr(stderr):
            rc = checker.main()
        return rc, stdout.getvalue(), stderr.getvalue()

    def test_dict_typed_detail_citation_is_extracted(self):
        self.use_board({
            "id": checker.RELEASE_ROW,
            "detail": {
                "gitreins": {
                    "path": "history/2026-12-01/17acdc83/verdict.json",
                },
            },
        })

        cited = checker.cited_runs(checker.release_row_blob())

        self.assertEqual(cited, {"17acdc83": "2026-12-01"})

    def test_dict_typed_foreman_note_citation_is_extracted(self):
        self.use_board({
            "id": checker.RELEASE_ROW,
            "foreman_note": {"verdicts": "verdicts 38d548f2/9a0c5f44"},
        })

        cited = checker.cited_runs(checker.release_row_blob())

        self.assertEqual(cited, {"38d548f2": None, "9a0c5f44": None})

    def test_list_nested_strings_are_extracted(self):
        self.use_board({
            "id": checker.RELEASE_ROW,
            "reasoning": [
                {"notes": [["history/2026-12-07/d1da4915/verdict.json"]]},
            ],
        })

        cited = checker.cited_runs(checker.release_row_blob())

        self.assertEqual(cited, {"d1da4915": "2026-12-07"})

    def test_json_encoded_detail_string_still_is_extracted(self):
        self.use_board({
            "id": checker.RELEASE_ROW,
            "detail": json.dumps({
                "gitreins": "history/2026-12-01/17acdc83/verdict.json",
            }),
        })

        cited = checker.cited_runs(checker.release_row_blob())

        self.assertEqual(cited, {"17acdc83": "2026-12-01"})

    def test_real_release_row_with_dict_detail_passes_full_checker(self):
        rows = []
        with REAL_BOARD.open(encoding="utf-8") as fh:
            for line in fh:
                if not line.strip():
                    continue
                row = json.loads(line)
                if row.get("id") == checker.RELEASE_ROW:
                    rows.append(row)
        self.assertTrue(rows, f"{checker.RELEASE_ROW} absent from {REAL_BOARD}")

        checker.BOARD = REAL_BOARD
        try:
            expected = checker.cited_runs(checker.release_row_blob())
        finally:
            checker.BOARD = self.board
        self.assertEqual(
            set(expected), {"17acdc83", "38d548f2", "9a0c5f44", "d1da4915"}
        )

        converted = copy.deepcopy(rows)
        converted_detail = False
        for row in converted:
            if isinstance(row.get("detail"), str):
                row["detail"] = json.loads(row["detail"])
                self.assertIsInstance(row["detail"], dict)
                converted_detail = True
        self.assertTrue(converted_detail, "sandbox did not re-encode detail as a dict")
        self.use_board(converted)

        self.assertEqual(checker.cited_runs(checker.release_row_blob()), expected)
        rc, stdout, stderr = self.run_main()

        self.assertEqual(rc, 0, stderr)
        self.assertIn("OK", stdout)
        for run in expected:
            self.assertIn(run, stdout)

    def test_zero_citations_in_any_field_type_fail_closed(self):
        self.use_board({
            "id": checker.RELEASE_ROW,
            "detail": {"nested": ["ordinary text", 7, True, None]},
            "foreman_note": {"nested": {"text": "still no run citation"}},
            "reasoning": ["nothing to export"],
        })

        rc, _, stderr = self.run_main()

        self.assertEqual(rc, 2)
        self.assertIn("no run ids cited", stderr)

    def test_missing_export_still_fails_closed_and_names_run(self):
        checker.EXPORTS = Path(self.tmp.name) / "empty-exports"
        self.use_board({
            "id": checker.RELEASE_ROW,
            "detail": {"citation": "history/2026-12-07/deadbeef/verdict.json"},
        })

        rc, _, stderr = self.run_main()

        self.assertEqual(rc, 2)
        self.assertIn("deadbeef", stderr)
        self.assertIn("no tracked export", stderr)


if __name__ == "__main__":
    unittest.main()
