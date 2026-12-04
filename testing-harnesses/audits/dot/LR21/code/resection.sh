#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4 LR21_FIXTURES="$PWD/fixtures"
root=$PWD; native=$(realpath "$1")
python3 - "$root" "$native" <<'PY' > variants/resection.json
import json,sys
r,n=sys.argv[1:]
d=json.load(open(r+'/variants/stock.json'))
d['Replace'][n+'/lr21_resection_test.go']=r+'/code/resection_test.go'
d['Replace'][n+'/lr21_identity_test.go']=r+'/code/identity_test.go'
print(json.dumps(d))
PY
(cd "$native"; "$g" test -overlay "$root/variants/resection.json" -c -o "$root/variants/resection.test")
for s in dev holdout;do
 LR21_CORPUS="$s" "variants/resection.test" -test.run '^TestLR21ResectionAfterPrune$' -test.v > "raw/resection-$s.log"
done

python3 - "$root" "$native" <<'PY2' > variants/identity-overlap.json
import json,sys
r,n=sys.argv[1:]
d=json.load(open(r+'/variants/overlap.json'))
d['Replace'][n+'/lr21_identity_test.go']=r+'/code/identity_test.go'
print(json.dumps(d))
PY2
(cd "$native"; "$g" test -overlay "$root/variants/identity-overlap.json" -c -o "$root/variants/identity-overlap.test")
for s in dev holdout;do
 for v in stock overlap;do
  exe="variants/resection.test"
  [[ $v == stock ]] || exe="variants/identity-overlap.test"
  LR21_CORPUS="$s" "$exe" -test.run '^TestLR21SectionIdentities$' -test.v > "raw/identity-$s-$v.log"
 done
 if diff -u <(sed -n 's/^.*LR21IDENTITY /LR21IDENTITY /p' "raw/identity-$s-stock.log") <(sed -n 's/^.*LR21IDENTITY /LR21IDENTITY /p' "raw/identity-$s-overlap.log") > "raw/identity-$s-diff.log"; then
  echo "$s: all recipe IDs and section refs identically selected" >> raw/identity-result.log
 else
  echo "$s: recipe or section choices differ; see diff" >> raw/identity-result.log
 fi
done
