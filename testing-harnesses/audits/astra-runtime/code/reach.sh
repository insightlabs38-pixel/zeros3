#!/bin/bash
# No performance inference. A source overlay samples opportunities before
# the base-unit producer. Run on the candidate indicated in each receipt.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
unset HOLD PRIME_LONG FOOTPRINT HISTORY2 AUTH VERSIONS SIDE ZEROS3_G1_RETIRE_ALL
export NOTRACE=1 ZEROS3_WINDOW_CACHE_MIB=0
s=$(mktemp -d "${TMPDIR:?}/reach.XXXXXX")
python3 "$D/code/reach.py" "$s"
printf '{"Replace":{"%s/zeros3.go":"%s/zeros3.go","%s/zeros3_astra_lab_test.go":"%s/reach.go.txt"}}\n' "$PWD" "$s" "$PWD" "$s" > "$s/overlay.json"
git hash-object zeros3.go "$s/zeros3.go" "$s/reach.go.txt"
go test -vet=off -overlay "$s/overlay.json" -c -o "$s/reach" .
[[ $("$s/reach" -test.list '^TestAstraLab$') == TestAstraLab ]]
AUTH=1 HISTORY2=1 CASES='hist1/1537/3/64 hist2/3473/3/64 hist3/2093/1/40 hist4/0/1/24' "$s/reach" -test.run '^TestAstraLab$'
AUTH=1 CASES='hist4/1931/2/60 hist1/2591/4/60 hist3/0/3/40' "$s/reach" -test.run '^TestAstraLab$'
ZEROS3_G1_RETIRE_ALL=1 HOLD=1 CASES="exe/0/1/8 exe/6145/2/24" "$s/reach" -test.run '^TestAstraLab$'
export VERSIONS="$s/versions"
mkdir "$VERSIONS"
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
i=0
for ref in e00d657e8dedbd404197c7208f7387682378889b e8287d5713e25b58345e0d5306e30a1994bc1ce7 e89bcfb48c1a97ef43c3c23373cd5dd4ad7fbb90 06e2b9dda38e750dec5eec97804ce12a9b8eb350 "$pin"; do
 git merge-base --is-ancestor "$ref" "$pin"
 git show "$ref:zeros3.go" > "$VERSIONS/$i"
 i=$((i+1))
done
CASES='rev1/277/1/16 rev2/1903/3/36 rev3/3381/2/24 rev4/0/3/12' "$s/reach" -test.run '^TestAstraLab$'
