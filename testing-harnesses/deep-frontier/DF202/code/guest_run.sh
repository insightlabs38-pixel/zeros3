#!/bin/sh
# guest_run.sh BINARY NAMES OUTDIR JOBS: each named test in a process of its own; one line per test in OUTDIR/results.
bin=$(realpath "$1"); names=$2; out=$3; mkdir -p "$out"; : > "$out/results"
export bin out
xargs -n1 -P "$4" sh -c '
	n=$0; d=$(mktemp -d "${TMPDIR:-/tmp}/run.XXXXXX"); s=$(date +%s)
	TMPDIR=$d timeout 900 "$bin" -test.run "^$n\$" -test.v > "$out/$n.log" 2>&1; c=$?
	if [ $c -ne 0 ]; then r=FAIL; elif grep -q "^--- PASS" "$out/$n.log"; then r=PASS; elif grep -q "^--- SKIP" "$out/$n.log"; then r=SKIP; else r=NONE; fi
	echo "$r $n $(($(date +%s) - s))" >> "$out/results"; chmod -R u+w "$d"; rm -rf "$d"' < "$names"
