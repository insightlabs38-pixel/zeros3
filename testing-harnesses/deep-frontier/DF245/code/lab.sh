#!/bin/sh
# DF245 lab, from the repository root: sh testing-harnesses/deep-frontier/DF245/code/lab.sh WORKDIR   (about 8 minutes, 300 MB from
# snapshot.debian.org; nothing else should run). Writes WORKDIR/{files,orders,debian,scale,oracle}.txt.
set -eu
code=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd); cd "$code/../../../.."
w=$1; mkdir -p "$w/xz"
for d in 20261101 20261209 20261210 20261211 20261212 20261213 20261214 20261215; do
	[ -s "$w/xz/$d.xz" ] || { curl -fsSL -o "$w/xz/$d.tmp" "https://snapshot.debian.org/archive/debian/${d}T000000Z/dists/sid/main/binary-amd64/Packages.xz"; mv "$w/xz/$d.tmp" "$w/xz/$d.xz"; }
done
python3 "$code/deb.py" "$w/xz" "$w/deb"
go test -tags 'df236lab df245lab' -c -o "$w/lab.bin" .
: > "$w/oracle.txt"
for x in files orders debian; do
	DF245_DEB="$w/deb" DF245_OUT="$w" DF245_WORK=$x "$w/lab.bin" -test.run '^TestDF245Lab$' -test.v -test.timeout 20m > "$w/$x.txt" 2>&1
	python3 "$code/oracle.py" "$w/records-$x.jsonl" "$w/queries-$x.jsonl" >> "$w/oracle.txt"
done
"$w/lab.bin" -test.run '^TestDF245Scale$' -test.v > "$w/scale.txt" 2>&1
