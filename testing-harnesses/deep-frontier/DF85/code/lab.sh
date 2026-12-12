#!/bin/bash
# lab.sh ENGINE_TREE ARM OUTBIN : copies the DF85 lab harness and the arm file into ENGINE_TREE and builds a test binary.
# Then run e.g.: DF85_MANIFEST=fam/c-anyhow/manifest.tsv DF85_SCRIPT=put,conv,reopen,dissect OUTBIN -test.run '^TestDF85Lab$' -test.v
set -e
T=$1; ARM=$2; OUT=$3; D=$(cd "$(dirname "$0")" && pwd)
cp "$D/zeros3_df85lab_test.go.txt" "$T/zeros3_df85lab_test.go"
cp "$D/zeros3_df85arm_${ARM}_test.go.txt" "$T/zeros3_df85arm_test.go"
(cd "$T" && go test -tags df85lab -c -o "$OUT" .)
rm -f "$T/zeros3_df85lab_test.go" "$T/zeros3_df85arm_test.go"
