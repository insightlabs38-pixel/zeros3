#!/bin/bash
# triage.sh EVIDENCE N OUT [LOG]: rerun each failing test of a t1run evidence N times alone, fresh, under the same mode and
# extra env, and classify it: deterministic (N/N fail), flaky (k/N), not reproduced (0/N). A triage never turns a
# failure into a pass: its TSV is input for a human acknowledgement (t1run -ack prior-failure), not a gate result.
# Env: ENG, T1RUN, CACHE.
set -u
ev=$1 n=$2 out=$3 log=${4:-}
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
REG=${REG:-$(dirname "$0")/../raw/flakes/registry.tsv}
sig() { # sig LOG TEST: first failing assertion in TEST's "--- FAIL TEST" block of a t1run log; temp paths and long hex normalized
	python3 -I -c '
import re,sys
t=sys.argv[2]; inb=False
for l in open(sys.argv[1],errors="replace"):
    if l.startswith("--- FAIL "+t+" "): inb=True; continue
    if inb and l.startswith("--- FAIL: "): break
    m=re.search(r"(\w+_test\.go:\d+): (.*)",l) if inb else None
    if m:
        msg=re.sub(r"/\S+","<path>",m.group(2)); msg=re.sub(r"[0-9a-f]{16,}","<hex>",msg)
        print(m.group(1)+" "+msg[:120]); break
else: print("-")' "$1" "$2"
}
printf 'test\tmode\truns\tfailures\tclass\tsignature\tregistry\n' > "$out/triage.tsv"
while read -r t; do
	echo "$t" > "$out/one.txt"
	f=0
	for i in $(seq 1 "$n"); do
		args=(-mode "$mode" -root "$ENG" -cache "$CACHE" -fresh -batch 0 -tests "$out/one.txt" -evidence "$out/$t-$i.json")
		[ "$envs" != "-" ] && args+=(-env "$envs")
		"$T1RUN" "${args[@]}" > "$out/$t-$i.log" 2>&1 || f=$((f+1))
	done
	c="flaky"; [ "$f" = 0 ] && c="not-reproduced"; [ "$f" = "$n" ] && c="deterministic"
	s=-; [ -n "$log" ] && s=$(sig "$log" "$t") # the original failure's signature
	if [ "$s" = - ]; then for l in "$out/$t"-*.log; do s=$(sig "$l" "$t"); [ "$s" != - ] && break; done; fi
	file=${s%% *}
	known=$(awk -F'\t' -v t="$t" -v f="$file" '$1==t && index($3,f)==1 {print "known: " $4}' "$REG" | head -1)
	[ -z "$known" ] && known=$(awk -F'\t' -v t="$t" '$1==t {print "test known, signature not matched: " $3}' "$REG" | head -1)
	printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$t" "$mode" "$n" "$f" "$c" "$s" "${known:-new}" | tee -a "$out/triage.tsv"
	rm -f "$out"/"$t"-*.json # logs of failing reruns are kept for their signatures
done < "$out/failed.txt"
