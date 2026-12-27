#!/bin/sh
# DF234 lab and CLI receipt. From the repository root, on the candidate; PIN is a build of research/next 7db1c913.
set -e
out=${1:-/tmp/df234-lab}
rm -rf "$out"
DF234_LAB_OUT="$out" go test -tags df234lab -run TestDF234Lab -count=1 -v ./ | grep -v '^=== '
go build -o /tmp/z3 . && echo "then: the commands of raw/cli.txt in $out, new = /tmp/z3, pin = \$PIN"
