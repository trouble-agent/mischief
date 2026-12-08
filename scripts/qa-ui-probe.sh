#!/usr/bin/env bash
# ═══════════════════════════════════════════════════════════════════════════
# qa-ui-probe.sh — mischief's REPO-DECLARED serve-surface probe (MISCHIEF-OPS-009).
#
# mischief has no HTML surface by design: the only HTTP surface is the
# loopback Prometheus metrics listener (internal/daemon/metrics.go,
# DefaultMetricsAddr 127.0.0.1:9464, content-type text/plain); health.json is
# a FILE in the run dir, not an endpoint. The fleet QA harness
# (~/.hermes/scripts/bunker-qa.sh) accepts only "200 text/html" on its UI
# ports, so the ui-probe cell grades every mischief run "serves but no 200
# text/html surface found" — structurally UNVERIFIED forever. This script is
# the honest, product-aware replacement (precedent: MISCHIEF-DF-69): the
# harness owner can call it, or honor a URL/content-type knob, until then
# running it here is the repo's declared probe contract.
#
# Contract (MISCHIEF-OPS-009 AC-1/AC-3): HTTP 200 + NON-EMPTY text/plain
# body on the documented metrics URL. This probe never requests text/html.
#
# Modes:
#   default (full)        resolve the locally built binary, start
#                         `mischief serve --dir <scratch>` (its OWN scratch dir,
#                         never ~/.mischief), poll the metrics URL, exit 0 on
#                         hit. Every serve it starts is SIGTERM'd on exit.
#   QA_UI_PROBE_URL=<url> probe-only: poll <url> bounded — no serve started.
#                         This is the closed-port / foreign-URL arm used to
#                         prove the negative path.
#
# Exit codes:
#   0  measured hit: HTTP 200, non-empty text/plain body (print command +
#      URL + status + body bytes).
#   2  measured NO HTTP surface within the timeout — bounded, never hangs;
#      the refusal is named (serve log line for full mode, the transport
#      refusal for probe-only mode).
#   1  probe cannot run (no binary, build refused, usage) — not a surface
#      verdict.
#
# Knobs:
#   QA_UI_PROBE_BIN       binary to serve (default: bin/mischief, built via
#                         `make bin` when missing)
#   QA_UI_METRICS_ADDR    serve+poll this addr (default: the documented
#                         127.0.0.1:9464, collision-safe fallback to a free
#                         port in 7670..7699 with a printed note; if every
#                         fallback is also occupied the probe refuses with
#                         exit 1 rather than poll an occupied port — an
#                         occupied 9464 would otherwise grade a FOREIGN daemon
#                         as ours, because a metrics bind failure is non-fatal
#                         inside `mischief serve`)
#   QA_UI_PROBE_TIMEOUT   bounded poll seconds (default 30)
#   QA_UI_PROBE_URL       probe-only arm: poll this URL, do not start serve
# ═══════════════════════════════════════════════════════════════════════════
set -u

timeout="${QA_UI_PROBE_TIMEOUT:-30}"
url=""
serve_pid=""
scratch=""

cleanup() {
  if [ -n "$serve_pid" ]; then
    kill "$serve_pid" 2>/dev/null
    for _ in 1 2 3 4 5 6 7 8 9 10; do
      kill -0 "$serve_pid" 2>/dev/null || break
      sleep 0.2
    done
  fi
  if [ -n "$scratch" ] && [ -d "$scratch" ]; then
    rm -rf "$scratch"
  fi
}
trap cleanup EXIT

say() { printf 'qa-ui-probe: %s\n' "$*"; }

# ── probe-only arm (closed port / foreign URL) ──────────────────────────────
if [ -n "${QA_UI_PROBE_URL:-}" ]; then
  url="$QA_UI_PROBE_URL"
  deadline=$(( $(date +%s) + timeout ))
  last=""
  while [ "$(date +%s)" -lt "$deadline" ]; do
    out=$(curl --silent --show-error --max-time 2 --output /dev/null \
          --write-out '%{http_code}' "$url" 2>/dev/null) || out="curl-error"
    last="$out"
    if [ "$out" = "200" ]; then
      body=$(curl --silent --max-time 2 "$url" || true)
      say "mode=probe-only url=$url"
      say "refusal-arm result: HIT on a URL that was expected closed — investigate: the surface at $url is live"
      printf '%s' "$body" | wc -c
      exit 0
    fi
    sleep 0.5
  done
  say "mode=probe-only url=$url"
  say "refusal: no listener answered HTTP 200 on $url within ${timeout}s (last observed: $last, transport error class: connection refused/no HTTP surface — bounded, not a hang)"
  exit 2
fi

# ── full mode: binary + scratch + serve + metrics poll ──────────────────────
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
bin="${QA_UI_PROBE_BIN:-$root/bin/mischief}"

if [ ! -x "$bin" ]; then
  say "no executable binary at $bin — building with the documented install path (make bin)"
  if ! (cd "$root" && make bin); then
    say "refusal: make bin failed; run it (or point QA_UI_PROBE_BIN at an existing binary) — no surface verdict measured"
    exit 1
  fi
fi
[ -x "$bin" ] || { say "refusal: $bin still not executable after build"; exit 1; }

scratch=$(mktemp -d "${TMPDIR:-/tmp}/qa-ui-probe.XXXXXXXX")
serve_log="$scratch/serve.log"

addr="${QA_UI_METRICS_ADDR:-}"
if [ -z "$addr" ]; then
  # Documented default first; occupied → allocate, because `mischief serve`
  # logs a metrics bind failure and KEEPS RUNNING, so polling an occupied
  # default would grade someone else's surface as ours.
  addr="127.0.0.1:9464"
  if (exec 3<>"/dev/tcp/127.0.0.1/9464") 2>/dev/null; then
    exec 3<&- 2>/dev/null || true
    free_port=""
    for p in $(seq 7670 7699); do
      if ! (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null; then
        exec 3<&- 2>/dev/null || true
        free_port="$p"
        break
      fi
      exec 3<&- 2>/dev/null || true
    done
    if [ -n "$free_port" ]; then
      addr="127.0.0.1:$free_port"
      say "note: default 127.0.0.1:9464 occupied — serving+polling the allocated $addr instead (an occupied default would grade a foreign surface)"
    else
      say "refusal: default 127.0.0.1:9464 occupied and every fallback port 7670..7699 is also occupied — no honest metrics addr can be allocated; polling the occupied default would grade a foreign/local surface as ours (probe cannot run, not a surface verdict)"
      exit 1
    fi
  fi
fi
url="http://$addr/metrics"

serve_cmd="MISCHIEFD_METRICS_ADDR=$addr $bin serve --dir $scratch"
say "serve command: $serve_cmd"
say "polling: $url (timeout ${timeout}s)"
( cd "$root" && MISCHIEFD_METRICS_ADDR="$addr" "$bin" serve --dir "$scratch" ) >"$serve_log" 2>&1 &
serve_pid=$!

deadline=$(( $(date +%s) + timeout ))
last=""
while [ "$(date +%s)" -lt "$deadline" ]; do
  kill -0 "$serve_pid" 2>/dev/null || {
    say "refusal: serve exited early — log tail:"
    tail -n 5 "$serve_log" >&2
    exit 2
  }
  out=$(curl --silent --show-error --max-time 2 --output "$scratch/body.txt" \
        --write-out '%{http_code} %{content_type}' "$url" 2>/dev/null) || out="curl-error"
  last="$out"
  code=${out%% *}
  ctype=${out#* }
  if [ "$code" = "200" ] && [ -s "$scratch/body.txt" ] \
     && printf '%s' "$ctype" | grep -q '^text/plain'; then
    bytes=$(wc -c < "$scratch/body.txt")
    say "url=$url"
    say "http_status=200 content_type=$ctype body_bytes=$bytes"
    say "first_metrics_line: $(grep -m1 '^mischiefd_' "$scratch/body.txt" || true)"
    say "result: HIT — the serve surface answers 200 text/plain with a non-empty body (contract met)"
    exit 0
  fi
  sleep 0.5
done

say "refusal: no 200 text/plain surface on $url within ${timeout}s (bounded; last observed: $last)"
if grep -m1 'serve: metrics:' "$serve_log" 2>/dev/null; then
  say "named serve-log refusal quoted above — metrics bind failed while the daemon kept running"
else
  say "serve log tail (no metrics refusal line found):"
  tail -n 5 "$serve_log" >&2
fi
exit 2
