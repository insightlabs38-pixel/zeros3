#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma687/tmp ma687/store
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2350*1024*1024)) || exit 4
test "$(cat ma681/run.exit)" = 0
export TMPDIR="$r/ma687/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma687/filesystem.txt
python3 ma687/prepare.py df55/zeros3.go ma687/zeros3.go
gofmt -w ma687/zeros3.go
bash ma672/refresh-source.sh df55/zeros3.go ma687/zeros3.go >ma687/source-refresh.log
go build -gcflags=-live -trimpath -o ma687/liveness df55/zeros3.go >ma687/liveness-full.log 2>&1
go build -trimpath -o ma687/hold ma687/zeros3.go >ma687/build.log 2>&1
begin=$(grep -n '^func (s \*Store) AuthorityOptimize(' df55/zeros3.go | cut -d: -f1)
end=$(grep -n '^const authorityMemo ' df55/zeros3.go | cut -d: -f1)
gl=$(sed -n "${begin},${end}p" df55/zeros3.go | grep -n 'runtime.GC()' | cut -d: -f1)
gl=$((begin+gl-1))
grep -E "zeros3.go:${gl}:[0-9]+:.*live at call to GC" ma687/liveness-full.log >ma687/gc-stackmap.log || :
printf 'gc_source_line=%s\n' "$gl" >ma687/location.txt
sha256sum ma681/stock ma687/hold >ma687/binary.sha256
for family in typebox vuecore;do
 for arm in stock hold;do
  scratch="$(mktemp -d "$r/ma687/store/$family.$arm.XXXXXX")";store="$scratch/data"
  (cd ma681/source;MA681_MANIFEST="$r/lr337/corpus/$family/manifest.tsv" MA681_STORE="$store" ../seed.test -test.v -test.run '^TestMA681SeedOwnedUpgradeStore$' -test.count=1)>"ma687/$family.$arm.seed.log" 2>&1
  if test "$arm" = stock;then bin="$r/ma681/stock";else bin="$r/ma687/hold";fi
  cmd=(authority optimize -store "$store" -profile archive -order oldest -max-bases 3 -max-depth 4 -candidates 8 -min-saving 0.02)
  "$bin" "${cmd[@]}" >"ma687/$family.$arm.cold.json"
  for rep in 1 2 3;do "$bin" "${cmd[@]}" >"ma687/$family.$arm.$rep.json";done
  case "$scratch" in "$r"/ma687/store/"$family.$arm."*) rm -r -- "$scratch";;*) exit 5;;esac
 done
done
