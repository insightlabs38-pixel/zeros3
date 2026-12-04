#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export PATH="$(dirname "$go"):$PATH" GOMAXPROCS=4 MA31_FIXTURES="$PWD/fixtures"
root=$PWD; native=$(realpath "$1"); v="${2:?selected variant}"
for i in stock "$v"; do
 python3 - "$root" "$native" "$i" <<'PY' > "variants/physical-$i.json"
import json,sys
r,n,v=sys.argv[1:]
with open(r+'/variants/'+v+'.json') as f: c=json.load(f)
c['Replace'][n+'/ma31_manifest_test.go']=r+'/code/ma31_manifest_test.go'
print(json.dumps(c))
PY
 (cd "$native"; "$go" test -overlay "$root/variants/physical-$i.json" -c -o "$root/variants/physical-$i.test")
 "variants/physical-$i.test" -test.run '^TestMA31PhysicalManifest$' -test.v > "raw/physical-$i.log"
done
diff -u <(sed -E -n 's/^.*MA31PHYSICAL (.*) total_calls=.*/\1/p' raw/physical-stock.log) <(sed -E -n 's/^.*MA31PHYSICAL (.*) total_calls=.*/\1/p' "raw/physical-$v.log")
for i in 1 2 3 4 5; do
 for t in $([[ $((i%2)) == 1 ]] && echo "stock $v" || echo "$v stock"); do
  "variants/physical-$t.test" -test.run '^$' -test.bench '^BenchmarkMA31(Manifest(Scan|Build)|NativeELFBuild)$' -test.benchtime=95ms -test.benchmem -test.count=1 > "raw/pair-physical-$t-$i.log"
 done
done
(cd "$native"; "$go" test -overlay "$root/variants/physical-$v.json" -count=1 -v -run '^(TestMA31.*|TestRep(MerkleRevisionChainSections|MerkleVirtualSectionReuse|ELFSectionsPreserveGapsAndOverlaps|SharedChildAcrossFormatsAndRootLifecycle|CodecNestedProduction|CodecTemporaryWritesRespectDiskReserve|CodecSeekableRanges|S3TranscriptIdenticalInEveryMode))$' .) > raw/affected.log 2>&1
(cd "$native"; "$go" test -overlay "$root/variants/physical-$v.json" -race -count=1 -v -run '^(TestMA31.*|TestRep(MerkleRevisionChainSections|ConcurrentReadsMixedTiers))$' .) > raw/race.log 2>&1
(cd "$native"; "$go" test -overlay "$root/variants/physical-$v.json" -run '^$' -fuzz '^FuzzMA31ValidELFPartition$' -fuzztime=10s -parallel=2 .) > raw/fuzz.log 2>&1
"$go" build -o "variants/$v-standalone" "variants/$v.go"
printf 'MA31 %s: PHYSICAL_MATCHED AFFECTED_PASS RACE_PASS VALID_ELF_FUZZ_PASS BUILD_PASS\n' "$v"
