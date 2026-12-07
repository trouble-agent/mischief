#!/usr/bin/env bash
# Export a GitReins verdict JSON into the tracked audits store, redacted.
#
# Usage: tools/export-gitreins-verdict.sh <run-id>
#
# Source of truth is the host-local (gitignored) .gitreins/history/ tree in the
# canonical checkout: /home/kara/mischief/.gitreins/history/<date>/<run-id>/.
# The exported copy is redacted (absolute /home/... paths -> <HOME>) and lands
# under .coding-hermes/audits/gitreins/<date>/<run-id>/ together with a
# sha256sum -c compatible sidecar. Source-vs-export task_id/commit equality is
# verified here at export time; tools/check_verdict_exports.py re-checks only
# the tracked state (CI-safe, no .gitreins present).
set -euo pipefail

HISTORY_ROOT=/home/kara/mischief/.gitreins/history
DEST_ROOT=".coding-hermes/audits/gitreins"

fail() {
    echo "export-gitreins-verdict: ERROR: $*" >&2
    exit 1
}

[ $# -eq 1 ] || fail "usage: export-gitreins-verdict.sh <run-id> (got $# args)"
RUN_ID=$1

if [ ! -d "$HISTORY_ROOT" ]; then
    fail "gitreins history root absent: $HISTORY_ROOT"
fi

# Resolve the date directory holding this run id (glob over date dirs).
SRC_DIR=$(ls -d "$HISTORY_ROOT"/*/"$RUN_ID" 2>/dev/null | head -n1 || true)
if [ -z "$SRC_DIR" ]; then
    fail "no gitreins run '$RUN_ID' found under $HISTORY_ROOT/*/<date>/$RUN_ID/verdict.json"
fi
SRC_JSON="$SRC_DIR/verdict.json"
[ -f "$SRC_JSON" ] || fail "missing verdict.json for run $RUN_ID at $SRC_JSON"

# Refuse to export a verdict with no binding: it must carry both a task id and
# an evaluated commit.
TASK_ID=$(jq -r '.task_id // empty' "$SRC_JSON") || fail "jq failed reading .task_id from $SRC_JSON"
COMMIT=$(jq -r '.commit // empty' "$SRC_JSON") || fail "jq failed reading .commit from $SRC_JSON"
[ -n "$TASK_ID" ] || fail "source verdict $SRC_JSON lacks .task_id (refusing to export an unbound verdict)"
[ -n "$COMMIT" ] || fail "source verdict $SRC_JSON lacks .commit (refusing to export an unbound verdict)"

DATE_DIR=$(basename "$(dirname "$SRC_DIR")")
DEST_DIR="$DEST_ROOT/$DATE_DIR/$RUN_ID"
mkdir -p "$DEST_DIR"

# Redact absolute home paths: any /home/<user> prefix becomes <HOME> in the
# exported copy, so the tracked tree carries no host-specific paths.
redact_copy() {
    sed -e 's|/home/[A-Za-z0-9._-]*|<HOME>|g' "$1"
}

redact_copy "$SRC_JSON" > "$DEST_DIR/verdict.json"

# sha256sum -c compatible sidecar for the exported JSON only.
(
    cd "$DEST_DIR"
    sha256sum verdict.json | awk '{print $1"  "$2}' > verdict.json.sha256
) || fail "failed to write sha256 sidecar for $DEST_DIR/verdict.json"

# Post-write verification: same task_id/commit as the source, no /home/ paths
# left anywhere in the export.
EXPORT_TASK_ID=$(jq -r '.task_id // empty' "$DEST_DIR/verdict.json") || fail "jq failed on exported $DEST_DIR/verdict.json"
EXPORT_COMMIT=$(jq -r '.commit // empty' "$DEST_DIR/verdict.json") || fail "jq failed on exported $DEST_DIR/verdict.json"
[ "$EXPORT_TASK_ID" = "$TASK_ID" ] || fail "exported $DEST_DIR/verdict.json .task_id '$EXPORT_TASK_ID' != source '$TASK_ID'"
[ "$EXPORT_COMMIT" = "$COMMIT" ] || fail "exported $DEST_DIR/verdict.json .commit '$EXPORT_COMMIT' != source '$COMMIT'"
if grep -q '/home/' "$DEST_DIR/verdict.json"; then
    fail "exported $DEST_DIR/verdict.json still contains absolute /home/ paths (redaction failed)"
fi
if ! (cd "$DEST_DIR" && sha256sum -c verdict.json.sha256 >/dev/null 2>&1); then
    fail "sha256sum -c failed for $DEST_DIR/verdict.json.sha256"
fi

echo "export-gitreins-verdict: OK task_id=$TASK_ID commit=$COMMIT -> $DEST_DIR/verdict.json"
