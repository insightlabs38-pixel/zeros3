#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4 LR21_FIXTURES="$PWD/fixtures"
root=$PWD
native=$(realpath "$1")
v="${2:?selected native policy}"
for arm in stock "$v"; do
 python3 - "$root" "$native" "$arm" <<'PY' > "variants/signed-$arm.json"
import json,sys
r,n,v=sys.argv[1:]
doc=json.load(open(r+'/variants/'+v+'.json'))
doc['Replace'][n+'/lr21_signed_test.go']=r+'/code/signed_test.go'
print(json.dumps(doc))
PY
 (cd "$native"; "$g" test -overlay "$root/variants/signed-$arm.json" -count=1 -run '^TestLR21SignedRetained$' -v .) > "raw/signed-$arm.log" 2>&1
done
diff -u <(sed -n 's/^.*LR21SIGNED /LR21SIGNED /p' raw/signed-stock.log) <(sed -n 's/^.*LR21SIGNED /LR21SIGNED /p' "raw/signed-$v.log")
(cd "$native"; "$g" test -overlay "$root/variants/signed-$v.json" -count=1 -v -run '^TestRepMerkle(RevisionChainSections|VirtualSectionReuse)$' .) > raw/affected.log 2>&1
(cd "$native"; "$g" test -overlay "$root/variants/signed-$v.json" -count=1 -race -v -run '^(TestLR21SignedRetained|TestRepMerkle(RevisionChainSections|VirtualSectionReuse))$' .) > raw/race.log 2>&1
"$g" build -o "variants/$v-standalone" "variants/$v.go"
sha256sum zeros3.go "variants/$v.go" "patches/$v.patch" > raw/selected-digests.txt
echo LR21_NATIVE_SIGNED_RACE_AND_STANDALONE_PASS
