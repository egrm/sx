#!/usr/bin/env bash
set -euo pipefail

PASS=0
FAIL=0
BINARY="./sx"

red() { printf '\033[31m%s\033[0m\n' "$*"; }
green() { printf '\033[32m%s\033[0m\n' "$*"; }

assert() {
  local name="$1"
  shift
  if "$@" > /dev/null 2>&1; then
    green "PASS: $name"
    PASS=$((PASS + 1))
  else
    red "FAIL: $name"
    FAIL=$((FAIL + 1))
  fi
}

assert_output() {
  local name="$1"
  local expected="$2"
  shift 2
  local out
  out=$("$@" 2>&1) || true
  if echo "$out" | grep -q "$expected"; then
    green "PASS: $name"
    PASS=$((PASS + 1))
  else
    red "FAIL: $name (expected '$expected')"
    FAIL=$((FAIL + 1))
  fi
}

assert_json_field() {
  local name="$1"
  local field="$2"
  shift 2
  local out
  out=$("$@" 2>/dev/null)
  if echo "$out" | python3 -c "import sys,json; d=json.load(sys.stdin); assert '$field' in d" 2>/dev/null; then
    green "PASS: $name"
    PASS=$((PASS + 1))
  else
    red "FAIL: $name (missing field '$field')"
    FAIL=$((FAIL + 1))
  fi
}

assert_json_array() {
  local name="$1"
  shift
  local out
  out=$("$@" 2>/dev/null)
  if echo "$out" | python3 -c "import sys,json; d=json.load(sys.stdin); assert isinstance(d, list)" 2>/dev/null; then
    green "PASS: $name"
    PASS=$((PASS + 1))
  else
    red "FAIL: $name (not a JSON array)"
    FAIL=$((FAIL + 1))
  fi
}

assert_json_count() {
  local name="$1"
  local expected="$2"
  shift 2
  local out
  out=$("$@" 2>/dev/null)
  if echo "$out" | python3 -c "import sys,json; d=json.load(sys.stdin); assert len(d['results']) <= $expected, f'got {len(d[\"results\"])}'" 2>/dev/null; then
    green "PASS: $name"
    PASS=$((PASS + 1))
  else
    red "FAIL: $name (expected <= $expected results)"
    FAIL=$((FAIL + 1))
  fi
}

assert_fail() {
  local name="$1"
  shift
  if "$@" > /dev/null 2>&1; then
    red "FAIL: $name (expected failure)"
    FAIL=$((FAIL + 1))
  else
    green "PASS: $name"
    PASS=$((PASS + 1))
  fi
}

# Preflight
if [ -z "${SX_URL:-}" ]; then
  red "SX_URL not set - need a running SearXNG instance"
  exit 1
fi

# Build
echo "Building..."
cd "$(dirname "$0")"
go build -o sx . || { red "Build failed"; exit 1; }
echo

# Config
echo "=== Config ==="
assert_output "config default shows URL" "URL:" $BINARY config
assert_json_field "config json shows url" "url" $BINARY config --json
assert_json_field "config json shows source" "source" $BINARY config --json
echo

# Search - Markdown
echo "=== Search (Markdown) ==="
assert_output "default has markdown bullets" '^-' $BINARY "test" -n 3
assert_output "default has markdown links" '](https://' $BINARY "test" -n 3
assert "engine filter" $BINARY "test" -e google
assert "category filter" $BINARY "test" -c general
assert "time range" $BINARY "test" -t month
assert "pagination" $BINARY "test" -p 1
assert "safesearch" $BINARY "test" -s 1
assert "language" $BINARY "test" -l en
assert "multiple flags" $BINARY "test" -n 3 -e google -t week
echo

# Search - JSON
echo "=== Search (JSON) ==="
assert_json_field "basic search has query" "query" $BINARY "test" --json
assert_json_field "basic search has results" "results" $BINARY "test" --json
assert_json_count "limit flag works" 3 $BINARY "test" --json -n 3
assert_output "human alias has markdown bullets" '^-' $BINARY "test" --human -n 3
echo

# Answers
echo "=== Answers ==="
# Answers are non-deterministic (depends on DDG instant answers). Test the field exists when present.
assert_json_field "factual query has query field" "query" $BINARY "what is the speed of light" --json
echo

# Subcommands
echo "=== Subcommands ==="
assert_json_array "engines returns array" $BINARY engines --json
assert_json_array "categories returns array" $BINARY categories --json
assert_output "engines default has brackets" '\[' $BINARY engines
assert "categories default" $BINARY categories
assert_output "help shows usage" "USAGE" $BINARY help
echo

# Error cases
echo "=== Errors ==="
assert_fail "bad url fails" env SX_URL=http://localhost:1 $BINARY "test"
assert_output "error is json" '"error"' env SX_URL=http://localhost:1 $BINARY "test"
echo

# Summary
echo "========================"
echo "$((PASS+FAIL)) tests: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ] || exit 1
