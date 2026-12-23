#!/usr/bin/env bash
# Usage: scripts/trigger.sh <case>|all
# Builds the demo, sends one request, and saves the resulting log to logs/<case>.log
set -euo pipefail
cd "$(dirname "$0")/.."

BASE=http://127.0.0.1:8888/api
CASES="address cart first-item cancel refund setting report"

request() {
  local post=(curl -s -o /dev/null -w '%{http_code}\n' -X POST -H 'Content-Type: application/json')
  local get=(curl -s -o /dev/null -w '%{http_code}\n')
  case $1 in
    address)    "${get[@]}" "$BASE/users/2/address" ;;
    cart)       "${post[@]}" -d '{"userId":2,"sku":"sku-1","count":1}' "$BASE/cart" ;;
    first-item) "${get[@]}" "$BASE/orders/2/first-item" ;;
    cancel)     "${post[@]}" "$BASE/orders/1/cancel"; "${post[@]}" "$BASE/orders/1/cancel" ;;
    refund)     "${post[@]}" -d '{"amount":100}' "$BASE/orders/2/refund" ;;
    setting)    "${get[@]}" "$BASE/settings/pageSize" ;;
    report)     "${post[@]}" -d '{"day":"2026-12-25"}' "$BASE/reports" ;;
    *) echo "unknown case: $1 (use one of: $CASES, all)" >&2; return 1 ;;
  esac
}

if curl -s -o /dev/null http://127.0.0.1:8888/; then
  echo "port 8888 is already in use; stop that process first" >&2
  exit 1
fi

mkdir -p bin logs
go build -o bin/example .

pid=
trap '[ -z "$pid" ] || kill "$pid" 2>/dev/null || true' EXIT

[ "${1:-}" = all ] && set -- $CASES
[ $# -gt 0 ] || { echo "usage: $0 <case>|all   cases: $CASES" >&2; exit 1; }

for name in "$@"; do
  ./bin/example >"logs/$name.log" 2>&1 &
  pid=$!
  for _ in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:8888/ && break; sleep 0.1; done
  echo "== $name"
  request "$name" || true
  sleep 0.3
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
  pid=
  if grep -q 'panic\|runtime error\|interface conversion\|nil map\|closed channel' "logs/$name.log"; then
    echo "log saved: logs/$name.log"
  else
    echo "no panic found in logs/$name.log" >&2; exit 1
  fi
done
