#!/bin/bash
set -euo pipefail
repo=${1:?repo}
cp code/policy_test.go full/ma57_policy_test.go
for m in stock wholegate;do
 bash code/native.sh "$repo" "$m"
 set +e
 "tmp/$m.test" -test.v -test.count=1 -test.run '^TestMA57WholePriceCachePolicy$' -test.timeout 6m >"raw/policy-$m.txt" 2>&1
 outcome=$?
 set -e
 printf '%s %s\n' "$m" "$outcome" >>raw/policy-exits.txt
done
