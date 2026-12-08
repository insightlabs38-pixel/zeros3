#!/usr/bin/env bash
# Read-only acquisition. Run in a new scratch directory with enough capacity.
set -euo pipefail
if (( $# != 1 )); then printf '%s\n' 'usage: fetch-df55-test-source.sh NEW_OUTPUT_DIR' >&2; exit 2; fi
pin=32b1e8b7d51b6054752a5f858e02a30b01f0fd28
mkdir -- "$1"
out="$(cd "$1";pwd)"
curl -fLsS --retry 2 "https://codeload.github.com/insightlabs38-pixel/zeros3/tar.gz/$pin" |
 tar -xz -C "$out" --strip-components=1 --wildcards '*/zeros3.go' '*/go.mod' '*/zeros3*_test.go'
(cd "$out";printf '%s  %s\n' 7d13ee64d8d6f02cf86d4827bf2829b401d5989626232e4bdf01435ebd155116 zeros3.go | sha256sum -c -)
