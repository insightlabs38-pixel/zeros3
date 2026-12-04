#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export GOMAXPROCS=4 MA31_FIXTURES="$PWD/fixtures"
native=$(realpath "$1");r=$PWD;v="${2:-selected}"
overlay="$r/variants/physical-$v.json"
(cd "$native"; "$go" test -overlay "$overlay" -count=1 -v -run '^(TestMA31.*|TestRep(MerkleRevisionChainSections|MerkleVirtualSectionReuse|ELFSectionsPreserveGapsAndOverlaps|SharedChildAcrossFormatsAndRootLifecycle|CodecNestedProduction|CodecTemporaryWritesRespectDiskReserve|CodecSeekableRanges|S3TranscriptIdenticalInEveryMode))$' .) > raw/affected.log 2>&1
(cd "$native"; "$go" test -overlay "$overlay" -race -count=1 -v -run '^(TestMA31.*|TestRep(MerkleRevisionChainSections|ConcurrentReadsMixedTiers))$' .) > raw/race.log 2>&1
(cd "$native"; "$go" test -overlay "$overlay" -run '^$' -fuzz '^FuzzMA31ValidELFPartition$' -fuzztime=10s -parallel=2 .) > raw/fuzz.log 2>&1
"$go" build -o "variants/$v-standalone" "variants/$v.go"
sha256sum zeros3.go "variants/$v.go" "patches/$v.patch" > raw/selected-digests.txt
echo MA31_PATCH_QUALIFICATION_PASS
for i in 1 2 3 4 5 6 7; do
 for t in $([[ $((i%2)) == 1 ]] && echo "$v stock" || echo "stock $v"); do
  { time -p "variants/physical-$t.test" -test.run '^$' -test.bench '^BenchmarkMA31ManifestBuild$/^(SHA1|SHA3)$' -test.benchtime=5x -test.benchmem -test.count=1; } > "raw/pair-long-$t-$i.log" 2>&1
 done
done
python3 code/summarize.py long > raw/metrics-long.tsv
echo MA31_PHYSICAL_RETEST_PASS
