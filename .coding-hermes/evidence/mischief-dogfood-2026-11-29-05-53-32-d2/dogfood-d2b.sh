#!/bin/sh
# delivery 2 second timing arm — sanctioned profile run, fresh target d2c
set -u
H=/home/bunker-4e8b04d4
M="$H/mischief"
EV="$H/evidence"
t0=$(date +%s%N)
MISCHIEF_SANCTION=1 MISCHIEF_SANCTION_FILE="$H/mischief-sanction" "$M" profile run storage/short-write \
  --target scratch:/tmp/mischief-profile-target-d2c --json --seed 7 \
  --profiles-dir "$H/catalog/profiles" --catalog-dir "$H/catalog/faults" \
  > "$EV/armB2.out" 2> "$EV/armB2.err"
rc=$?
t1=$(date +%s%N)
/bin/echo "armB2 rc=$rc wall_ms=$(( (t1 - t0) / 1000000 ))"
/bin/echo "armB2 rc=$rc wall_ms=$(( (t1 - t0) / 1000000 ))" >> "$EV/SUMMARY.txt"
exit $rc
