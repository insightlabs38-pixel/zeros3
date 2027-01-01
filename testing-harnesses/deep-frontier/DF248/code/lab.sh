#!/bin/sh
# DF248 lab: arms one after the other, a process each. lab.sh IN OUT [ARM...]; IN is what prep.py made, an arm is "SET LAYOUT TARGET_KIB".
set -eu
in=$1; out=$2; shift 2
root=$(CDPATH= cd -- "$(dirname -- "$0")/../../../.." && pwd)
bin=$(mktemp -d); trap 'rm -rf "$bin"' EXIT
(cd "$root" && go test -tags df248lab -c -o "$bin/lab.test" .)
cd "$bin"
[ $# -gt 0 ] || set -- "fashion block 0" "fashion block 16" "fashion block 256" "fashion binary 0" "fashion flat 0" "fashion block 0" \
	"dbpedia block 0" "dbpedia block 16" "dbpedia block 256" "dbpedia binary 0" "dbpedia flat 0" "dbpedia block 0" \
	"nips block 0" "nips block 16" "nips block 256" "nips binary 0" "nips flat 0" "kos block 0" "kos binary 0" "kos flat 0" \
	"sift block 0" "sift block 16" "sift block 256" "sift binary 0" "sift flat 0" "sift block 0" \
	"glove block 0" "glove block 16" "glove block 256" "glove binary 0" "glove flat 0"
for a; do
	DF248_IN=$in DF248_ARM=$a DF248_DUMP=$out.${a%% *} ./lab.test -test.run 'TestDF248Lab$' -test.timeout 600s | grep -v '^PASS' | tee -a "$out"
done
