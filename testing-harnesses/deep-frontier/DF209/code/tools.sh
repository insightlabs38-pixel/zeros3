#!/bin/bash
# tools.sh ZEROS3 STORE VOLUME STATES...   Programs that know nothing of ZeroS3 take what it says about changes (generations in the order of STATES).
set -eu
z=$1 store=$2 vol=$3; shift 3; states=("$@"); w=$(mktemp -d); trap 'kill $srv 2>/dev/null; rm -rf "$w"' EXIT
gens=($("$z" volume generations -store "$store" "$vol" | tr -d '[] \n' | tr , ' '))
"$z" serve -store "$store" -addr 127.0.0.1:9490 -nbd "$w/s" 2>"$w/log" & srv=$!; until [ -S "$w/s" ]; do kill -0 $srv; sleep .05; done
e="-endpoint http://127.0.0.1:9490"
echo "== Ceph's rbd: merge-diff of single steps gives what one step gives"
"$z" volume export-diff $e -gen ${gens[0]} -out "$w/0" "$vol" >/dev/null
cp "$w/0" "$w/all"
for i in $(seq 1 $((${#gens[@]} - 1))); do
	"$z" volume export-diff $e -from ${gens[i-1]} -gen ${gens[i]} -out "$w/$i" "$vol" | tr -d '\n '; echo
	rbd merge-diff "$w/all" "$w/$i" "$w/m" >/dev/null 2>&1; mv "$w/m" "$w/all"
	r=$("$z" volume import-diff -store "$w/new$i" "$w/all" | sed -n 's/.*"volume": "\(.*\)".*/\1/p')
	"$z" volume export -store "$w/new$i" -out "$w/raw" "$r" >/dev/null; cmp "$w/raw" "${states[i]}" && echo "merged 0..$i: exact"; rm "$w/raw"
done
echo "== a merged difference (version 1 or 2, by rbd) onto a volume that holds the first state"
last=$((${#gens[@]} - 1)); cp "$w/1" "$w/d"; for i in $(seq 2 $last); do rbd merge-diff "$w/d" "$w/$i" "$w/m" >/dev/null 2>&1; mv "$w/m" "$w/d"; done
r=$("$z" volume import-diff -store "$w/base" "$w/0" | sed -n 's/.*"volume": "\(.*\)".*/\1/p')
"$z" volume import-diff -store "$w/base" -volume "$r" "$w/2" 2>&1 && { echo "A WRONG BASE WAS TAKEN"; exit 1; } | sed "s/$vol/VOLUME/g; s/$r/COPY/g"
"$z" volume import-diff -store "$w/base" -volume "$r" "$w/d" >/dev/null; "$z" volume export -store "$w/base" -out "$w/raw" "$r" >/dev/null; cmp "$w/raw" "${states[last]}" && echo "exact"
if "$z" volume export -store "$w/base" -out "$w/fs" "$r" >/dev/null && file -b "$w/fs" 2>/dev/null | grep -q ext4 || debugfs -R stats "$w/fs" >/dev/null 2>&1; then e2fsck -fn "$w/fs" 2>&1 | tail -1; fi
echo "== nbdinfo and qemu-img see the same changed ranges as 'volume changes'"
for i in $(seq 1 $last); do
	"$z" volume changes $e -from ${gens[i-1]} -gen ${gens[i]} "$vol" | tr -c '0-9\n' ' ' | awk '{print $1, $2}' >"$w/a"
	nbdinfo --map=qemu:dirty-bitmap:${gens[i-1]} "nbd+unix:///$vol@${gens[i]}?socket=$w/s" | awk 'BEGIN {end = -1} $3 == 1 {if ($1 == end) n += $2; else {if (n) print at, n; at = $1; n = $2} end = $1 + $2} END {if (n) print at, n}' >"$w/b"
	qemu-img map --output=json --image-opts "driver=nbd,server.type=unix,server.path=$w/s,export=$vol@${gens[i]},x-dirty-bitmap=qemu:dirty-bitmap:${gens[i-1]}" |
		python3 -c 'import json,sys
o=[]
for x in json.load(sys.stdin):
  if not x["data"]:
    if o and sum(o[-1])==x["start"]: o[-1][1]+=x["length"]
    else: o.append([x["start"],x["length"]])
for a in o: print(*a)' >"$w/c"
	cmp "$w/a" "$w/b" && cmp "$w/a" "$w/c" && echo "step $i: $(wc -l <"$w/a") ranges, $(awk '{n += $2} END {print n}' "$w/a") bytes, all three equal"
done
