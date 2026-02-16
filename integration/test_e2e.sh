#!/bin/bash
set -euo pipefail

BINARY="./bin/go-grep"
TESTDATA="./testdata/sample.txt"
RESULTS_DIR="./integration/test_results"
COUNT=0

mkdir -p "$RESULTS_DIR"

run_test() {
    COUNT=$((COUNT+1))
    local msg=$1
    shift
    echo "== Test $COUNT: $msg"
    
    local ref="$RESULTS_DIR/ref$COUNT.txt"
    local out="$RESULTS_DIR/out$COUNT.txt"

    grep "$@" "$TESTDATA" > "$ref" || true
    $BINARY "$@" "$TESTDATA" > "$out" || true
    
    diff -u "$ref" "$out"
}

run_test "simple match" "foo"
run_test "ignore case" "-i" "FOO"
run_test "invert match" "-v" "foo"
run_test "count matches" "-c" "apple"
run_test "line numbers" "-n" "ok"
run_test "fixed strings" "-F" "Regex check: [a-z]"
run_test "context after" "-A" "2" "date"
run_test "context around" "-C" "1" "match"

echo "All tests passed!"
