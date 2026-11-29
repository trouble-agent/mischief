#!/bin/sh
# mischief dogfood delivery 2 — tick mischief-dogfood-2026-11-29-05-53-32
# Sanctioned storage/short-write profile run on an ephemeral bunker agent.
# Repo isolation contract (docs/chaos/MSF-022): the scheduler host never carries
# a sanction marker; both arms run agent-side, targets are agent /tmp scratch.
set -u
H=/home/bunker-4e8b04d4
M="$H/mischief"
EV="$H/evidence"
S="$EV/SUMMARY.txt"

/bin/echo "== identity ==" > "$S"
/bin/uname -a >> "$S" 2>&1
/usr/bin/cc --version >> "$S" 2>&1
/bin/echo "mischief stamp: $("$M" version)" >> "$S" 2>&1

/bin/echo "== arm A: unsanctioned control (env stripped) ==" >> "$S"
t0=$(date +%s%N)
env -u MISCHIEF_SANCTION -u MISCHIEF_SANCTION_FILE "$M" profile run storage/short-write \
  --target scratch:/tmp/mischief-profile-target-d2a --json --seed 7 \
  --profiles-dir "$H/catalog/profiles" --catalog-dir "$H/catalog/faults" \
  > "$EV/armA.out" 2> "$EV/armA.err"
rcA=$?
t1=$(date +%s%N)
/bin/echo "armA rc=$rcA wall_ms=$(( (t1 - t0) / 1000000 ))" >> "$S"

/bin/echo "== arm B: sanctioned (marker + env) ==" >> "$S"
printf 'dogfood delivery 2 of tick mischief-dogfood-2026-11-29-05-53-32: sanctioned scratch profile run on ephemeral bunker agent 4e8b04d4\n' > "$H/mischief-sanction"
t0=$(date +%s%N)
MISCHIEF_SANCTION=1 MISCHIEF_SANCTION_FILE="$H/mischief-sanction" "$M" profile run storage/short-write \
  --target scratch:/tmp/mischief-profile-target-d2b --json --seed 7 \
  --profiles-dir "$H/catalog/profiles" --catalog-dir "$H/catalog/faults" \
  > "$EV/armB.out" 2> "$EV/armB.err"
rcB=$?
t1=$(date +%s%N)
/bin/echo "armB rc=$rcB wall_ms=$(( (t1 - t0) / 1000000 ))" >> "$S"

/bin/echo "== target files after arms ==" >> "$S"
/bin/ls -la /tmp/mischief-profile-target-d2a /tmp/mischief-profile-target-d2b >> "$S" 2>&1
/bin/echo "== run dir ==" >> "$S"
/bin/ls -la "$H/.mischief/runs/profile" >> "$S" 2>&1
/bin/echo "== run dir contents ==" >> "$S"
for f in "$H"/.mischief/runs/profile/*/*; do
  /bin/echo "--- $f" >> "$S"
  /bin/cat "$f" >> "$S" 2>&1
done

/bin/echo "== sanction marker on agent ==" >> "$S"
/bin/cat "$H/mischief-sanction" >> "$S" 2>&1
/bin/echo "== SUMMARY done ==" >> "$S"
/bin/cat "$S"
