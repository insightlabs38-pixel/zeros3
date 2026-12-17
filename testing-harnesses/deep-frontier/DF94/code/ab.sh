#!/bin/sh
# DF94 interleaved cold A/B: ab.sh OUT FAMDIR REPS SET... ; binaries $BIN/{base,cand}.test (tag df94lab).
# Each run is a fresh process (cold pass, no plan cache); rows: set rep arm DF94OPT fields + DF94PLANNED objective.
out=$1; fam=$2; reps=$3; shift 3
for set in "$@"; do
	for r in $(seq 1 "$reps"); do
		for arm in ${ARMS:-base cand}; do
			o=$(DF94_MANIFEST=$fam/$set/manifest.tsv "$BIN/$arm.test" -test.run '^TestDF94OptLab$' 2>&1)
			l=$(printf '%s\n' "$o" | grep '^DF94OPT' | cut -f2-)
			obj=$(printf '%s\n' "$o" | grep '^DF94PLANNED' | sed 's/.*Objective:\([^ ]*\).*/\1/')
			bytes=$(printf '%s\n' "$o" | grep '^DF94PLANNED' | sed 's/.*{Name:global ReadWeight:[0-9]* Bytes:\([0-9]*\).*/\1/')
			ok=$(printf '%s\n' "$o" | grep -c '^--- PASS')
			printf '%s\t%s\t%s\t%s\tobjective=%s\tplanbytes=%s\tpass=%s\n' "$set" "$r" "$arm" "$l" "$obj" "$bytes" "$ok" >> "$out"
		done
	done
done
