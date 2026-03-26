#!/bin/bash

PROMPT="${1:-Покажи последнее сообщение в #help_mp3 и кто его написал}"

parse() {
  python3 -c "
import sys, json
d = json.load(sys.stdin)
u = d.get('usage', {})
print(d.get('duration_ms', 0))
print(d.get('num_turns', 0))
print(u.get('input_tokens', 0))
print(u.get('output_tokens', 0))
print(u.get('cache_read_input_tokens', 0))
print(u.get('cache_creation_input_tokens', 0))
print(round(d.get('total_cost_usd', 0), 4))
"
}

run_test() {
  local name=$1 dir=$2
  echo "=== $name ==="
  local out=$(cd "$dir" && claude -p "$PROMPT" --output-format json 2>/dev/null)

  local stats
  stats=$(echo "$out" | parse)
  local ms=$(echo "$stats" | sed -n '1p')
  local turns=$(echo "$stats" | sed -n '2p')
  local input=$(echo "$stats" | sed -n '3p')
  local output=$(echo "$stats" | sed -n '4p')
  local cache_read=$(echo "$stats" | sed -n '5p')
  local cache_create=$(echo "$stats" | sed -n '6p')
  local cost=$(echo "$stats" | sed -n '7p')
  local sec=$((ms / 1000))

  echo "Time:         ${sec}s (${ms}ms)"
  echo "Turns:        ${turns}"
  echo "Input:        ${input} tokens"
  echo "Output:       ${output} tokens"
  echo "Cache read:   ${cache_read} tokens"
  echo "Cache create: ${cache_create} tokens"
  echo "Cost:         \$${cost}"
  echo

  eval "${name}_SEC=$sec"
  eval "${name}_INPUT=$input"
  eval "${name}_OUTPUT=$output"
  eval "${name}_TURNS=$turns"
  eval "${name}_COST=$cost"
}

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
run_test FUSE "$SCRIPT_DIR/fuse"
run_test MCP "$SCRIPT_DIR/mcp"

echo "=== Comparison ==="
printf "%-6s %5s %6s %7s %7s %8s\n" "" "Time" "Turns" "Input" "Output" "Cost"
printf "%-6s %4ss %6s %7s %7s %8s\n" "FUSE" "$FUSE_SEC" "$FUSE_TURNS" "$FUSE_INPUT" "$FUSE_OUTPUT" "\$$FUSE_COST"
printf "%-6s %4ss %6s %7s %7s %8s\n" "MCP" "$MCP_SEC" "$MCP_TURNS" "$MCP_INPUT" "$MCP_OUTPUT" "\$$MCP_COST"
