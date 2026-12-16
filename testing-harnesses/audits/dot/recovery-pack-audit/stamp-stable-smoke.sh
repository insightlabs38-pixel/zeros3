#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD"
d="$(mktemp -d /tmp/zeros3-stamp-smoke.XXXXXX)"
trap 'rm -rf -- "$d"' EXIT
. "$root/run-tools/run_phase.sh"
. "$root/run-tools/run-stamp-guard.sh"
. "$root/run-tools/stamp-precursor-stable.sh"
cd "$d"
mkdir -p a b stage/src stage/tmp stage/raw
printf 'source once\n' >a/unstamped.go
cp a/unstamped.go b/unstamped.go
cd stage/src
export AUDIT_INPUT_KEY=stable-stamp-smoke
try() {
    audit_stable_precursor "$1" ../tmp/precursor.go
    run_stamp_guard ../tmp/precursor.go source.go ../raw/stamp.log ../raw/engine.blob        bash -c 'printf x >>../raw/producer-calls; printf "stamp\n" >>source.go; printf "stamped\n"'
}
try ../../a/unstamped.go
try ../../b/unstamped.go
test "$(cat ../raw/producer-calls)" = x
printf 'new precursor\n' >../../b/unstamped.go
try ../../b/unstamped.go
test "$(cat ../raw/producer-calls)" = xx
printf 'corrupt log\n' >>../raw/stamp.log
try ../../b/unstamped.go
test "$(cat ../raw/producer-calls)" = xxx
printf '%s\n' 'Identical precursor at two paths: one producer call.'     'Changed bytes: restamped. Corrupted receipt log: restamped.'
