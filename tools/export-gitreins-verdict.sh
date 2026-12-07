#!/usr/bin/env bash
# Export one host-local GitReins verdict into the tracked evidence tree.
# Usage: tools/export-gitreins-verdict.sh <YYYY-MM-DD> <run-id>
#
# Copies .gitreins/history/<date>/<run-id>/verdict.json to
# .coding-hermes/audits/gitreins/<date>/<run-id>/verdict.json with every
# absolute home path redacted to <HOME>, then writes a sha256 sidecar
# alongside it that `sha256sum -c` can verify. The tree must stay
# shareable: no absolute /home/ paths survive, and the script refuses to
# leave an unredacted copy behind.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <YYYY-MM-DD> <run-id>" >&2
  exit 64
fi

DATE="$1"
RUN="$2"
SRC=".gitreins/history/${DATE}/${RUN}/verdict.json"
DST=".coding-hermes/audits/gitreins/${DATE}/${RUN}/verdict.json"

if [ ! -f "$SRC" ]; then
  echo "export-gitreins-verdict: no source verdict at $SRC" >&2
  exit 1
fi

mkdir -p "$(dirname "$DST")"
sed -E 's|/home/[A-Za-z0-9._-]+|<HOME>|g' "$SRC" > "$DST"

if grep -q '/home/' "$DST"; then
  echo "export-gitreins-verdict: redaction failed, /home/ still present in $DST" >&2
  rm -f "$DST"
  exit 1
fi

if ! jq -e '.task_id and .commit' "$DST" >/dev/null; then
  echo "export-gitreins-verdict: $DST is missing task_id/commit fields" >&2
  exit 1
fi

if ! jq -e . "$DST" >/dev/null 2>&1; then
  echo "export-gitreins-verdict: redaction broke JSON validity for $DST" >&2
  exit 1
fi

( cd "$(dirname "$DST")" && sha256sum "$(basename "$DST")" > "$(basename "$DST").sha256" )

echo "exported $DST ($(wc -c < "$DST") bytes, sha256 $(cut -d' ' -f1 "$DST.sha256"))"
