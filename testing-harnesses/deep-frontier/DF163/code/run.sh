#!/bin/bash
# run.sh REPO OUT compose|transfer RTT_MS ROUNDS DIR...   (DIR: releases of one project, oldest first; DF163_CASE: cases to run)
# Builds the server and the lab from REPO and appends one JSON line per run to OUT.
set -euo pipefail
repo=$1 out=$2 what=$3 rtt=$4 rounds=$5; shift 5
work=$(mktemp -d "${LAB_TMP:-/var/tmp}/df163lab.XXXX"); trap 'rm -rf "$work"' EXIT
cp "$repo"/zeros3.go "$repo"/go.mod "$work"/
mkdir -p "$work/testdata" && cp -r "$repo"/testdata/. "$work/testdata/" 2>/dev/null || true
cp "$(dirname "$0")/zeros3_df163lab_test.go.txt" "$work/zeros3_df163lab_test.go"
cd "$work"
go build -o zeros3 . & go test -c -tags df163lab -o lab . & wait %1; wait %2
test=TestDF163LabCompose; [ "$what" = transfer ] && test=TestDF163LabTransfer
TMPDIR=$work DF163_BIN=$work/zeros3 DF163_DIRS="$*" DF163_RTT=$rtt DF163_ROUNDS=$rounds ./lab -test.run "^$test\$" -test.timeout 30m | tee -a "$out" | grep '^{' | cut -c1-260
