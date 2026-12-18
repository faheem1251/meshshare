#!/usr/bin/env bash
set -euo pipefail
work=$(mktemp -d)
pids=()
cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  wait || true
  rm -rf "$work"
}
trap cleanup EXIT
url=http://127.0.0.1:18080
bin/tracker -listen 127.0.0.1:18080 &
pids+=("$!")
dd if=/dev/urandom of="$work/file" bs=1M count=64 status=none
bin/meshshare create "$work/file"
for port in 19001 19002; do
  bin/meshshare seed -tracker "$url" -listen "127.0.0.1:$port" -heartbeat 1s "$work/file" &
  pids+=("$!")
done
sleep 1
download=(bin/meshshare download -tracker "$url" -out "$work/out" "$work/file.mesh")
"${download[@]}" >"$work/first" &
pid=$!
for i in {1..500}; do
  if grep -q 'chunk ' "$work/first"; then break; fi
  sleep 0.005
done
kill -KILL "$pid"
wait "$pid" || true
"${download[@]}" >"$work/second"
head -1 "$work/second"
head -1 "$work/second" | grep -Eq 'Verified [1-9][0-9]*/128'
sha256sum "$work/file" "$work/out/file"
cmp "$work/file" "$work/out/file"
