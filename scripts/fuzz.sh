#!/bin/sh
# Fuzzes one target of the rules engine (docs/wiki/Fuzzing.md); the
# mise fuzz tasks run it.
#
#   scripts/fuzz.sh TARGET PACKAGE
#
# TARGET is the fuzz test's whole name; PACKAGE is relative to the repo
# root. FUZZTIME (default 10m): how long to fuzz; MINIMIZE (default
# 5s): how long to shrink a failing input.
set -eu

cd "$(dirname "$0")/.."
exec go test -run '^$' -fuzz="^$1\$" -fuzztime="${FUZZTIME:-10m}" -fuzzminimizetime="${MINIMIZE:-5s}" "$2"
