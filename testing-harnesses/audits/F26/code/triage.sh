#!/bin/bash
# triage.sh EVIDENCE N OUT: rerun each failing test of a t1run evidence N times alone, fresh, under the same mode and
# extra env, and classify it: deterministic (N/N fail), flaky (k/N), not reproduced (0/N). A triage never turns a
# failure into a pass: its TSV is input for a human acknowledgement (t1run -ack prior-failure), not a gate result.
# Env: ENG, T1RUN, CACHE.
set -u
ev=$1 n=$2 out=$3
mkdir -p "$out"
read -r mode envs < <(python3 -I -c '
import json,sys,shlex
e=json.load(open(sys.argv[1]))
cmd=e.get("command","")
env=""
parts=shlex.split(cmd)
for i,p in enumerate(parts):
    if p=="-env" and i+1<len(parts): env=parts[i+1]
    if p.startswith("-env="): env=p[5:]
print(e["mode"], env or "-")' "$ev")
python3 -I -c 'import json,sys; [print(t) for t in sorted(set(json.load(open(sys.argv[1])).get("failed") or []))]' "$ev" > "$out/failed.txt"
printf 'test\tmode\truns\tfailures\tclass\n' > "$out/triage.tsv"
while read -r t; do
	echo "$t" > "$out/one.txt"
	f=0
	for i in $(seq 1 "$n"); do
		args=(-mode "$mode" -root "$ENG" -cache "$CACHE" -fresh -batch 0 -tests "$out/one.txt" -evidence "$out/$t-$i.json")
		[ "$envs" != "-" ] && args+=(-env "$envs")
		"$T1RUN" "${args[@]}" > "$out/$t-$i.log" 2>&1 || f=$((f+1))
	done
	c="flaky"; [ "$f" = 0 ] && c="not-reproduced"; [ "$f" = "$n" ] && c="deterministic"
	printf '%s\t%s\t%s\t%s\t%s\n' "$t" "$mode" "$n" "$f" "$c" | tee -a "$out/triage.tsv"
	rm -f "$out"/"$t"-*.json
done < "$out/failed.txt"
