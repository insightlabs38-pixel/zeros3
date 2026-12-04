#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4
root=$(pwd); ma30=$(realpath "$1"); native=$(realpath "$2")
export MA30_FIXTURES="$ma30/native-fixtures" MA30_SQLITE="$ma30/field.db" MA30_TAR="$3"
echo "Native port uses tested DF37 engine at d168103a." > raw/df37-digests.txt
sha256sum "$native/zeros3.go" variants/df37-sized.go >>raw/df37-digests.txt
for v in stock sized; do
 src="$native/zeros3.go"; [[ $v = stock ]] || src="$root/variants/df37-sized.go"
 python3 - "$native" "$root" "$ma30" "$src" <<'PY' > "variants/df37-$v.json"
import json,sys
n,r,m,s=sys.argv[1:]
paths={'zeros3.go':s,'lr20_native_test.go':r+'/native_test.go','lr20_signer_test.go':r+'/signer_test.go','lr20_slow_test.go':r+'/slow_test.go','ma30_native_test.go':m+'/native_test.go','ma30_tar_fixture_test.go':m+'/tar_fixture_test.go'}
print(json.dumps({'Replace':{n+'/'+x:y for x,y in paths.items()}}))
PY
 (cd "$native"; "$go" test -overlay "$root/variants/df37-$v.json" -c -o "$root/variants/df37-$v.test")
 "variants/df37-$v.test" -test.run '^TestLR20Native(Signed|EarlyClose)$' -test.v > "raw/df37-exact-$v.log"
done
diff -u <(grep 'LR20SIGNED ' raw/df37-exact-stock.log) <(grep 'LR20SIGNED ' raw/df37-exact-sized.log)
for i in 1 2 3 4 5;do
 for v in $([[ $((i%2)) == 1 ]] && echo 'stock sized' || echo 'sized stock');do
  "variants/df37-$v.test" -test.run '^$' -test.bench '^BenchmarkLR20Native$/^(SQLite4K|CARIndex4K|Tar1B|Tar4K|Tar64K|TarTailAfterPiece|TarWhole)$' -test.benchtime=70ms -test.benchmem -test.count=1 > "raw/df37-$v-$i.log"
 done
done
(cd "$native"; "$go" test -overlay "$root/variants/df37-sized.json" -race -count=1 -v -run '^(TestLR20Native(Signed|EarlyClose)|TestLR20SlowSignedOwner|TestRep(S3TranscriptIdenticalInEveryMode|ConcurrentReadsMixedTiers|ConcurrentPutsAndReads))$' .) > raw/df37-race.log 2>&1
"$go" build -o variants/df37-sized-standalone variants/df37-sized.go
echo DF37_PORT_PASS
