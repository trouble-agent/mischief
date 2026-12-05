#!/usr/bin/env python3
"""Regression tests for the gen-docs GFM table renderer (escaped pipes)."""

from __future__ import annotations

import importlib.util
import re
import sys
import unittest
from pathlib import Path


REPO = Path(__file__).resolve().parents[1]


def load_gen_docs():
    """Import tools/gen-docs.py by path (the filename has a hyphen)."""
    spec = importlib.util.spec_from_file_location("gen_docs", REPO / "tools" / "gen-docs.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


gen_docs = load_gen_docs()
render = gen_docs.render


def render_row(md_row: str) -> str:
    """Render a one-body-row GFM table through the real renderer."""
    md = "| verb | v0.1 | arguments | returns |\n"
    md += "| --- | --- | --- | --- |\n"
    md += md_row + "\n"
    html = render(md)
    m = re.search(r"<tbody>\s*(<tr>.*?</tr>)", html)
    assert m is not None, f"no table row in rendered output:\n{html}"
    return m.group(0)


class GenDocsTableEscapeTests(unittest.TestCase):
    def test_escaped_pipe_in_code_span_does_not_split_cells(self) -> None:
        # Exactly the PRD's land-row shape: an escaped pipe inside a code span.
        row = render_row(
            "| `mischief land (--hold h-abc123 \\| --all) [--dir D]`"
            " | shipped | selector | note |"
        )

        # (a) exactly four td elements, not one cell per pipe.
        self.assertEqual(row.count("<td>"), 4)
        # (b) the code span renders as one code element with the real pipe,
        #     no literal backticks and no backslash before the pipe.
        self.assertIn(
            "<code>mischief land (--hold h-abc123 | --all) [--dir D]</code>", row
        )
        self.assertNotIn("`", row)
        self.assertNotIn("\\|", row)

    def test_unescaped_pipe_still_splits_cells(self) -> None:
        # Regression guard for ordinary GFM tables: a bare pipe still splits.
        row = render_row("| a|b | shipped | selector | note |")

        self.assertEqual(row.count("<td>"), 5)
        self.assertIn("<td>a</td>", row)
        self.assertIn("<td>b</td>", row)


if __name__ == "__main__":
    unittest.main()
