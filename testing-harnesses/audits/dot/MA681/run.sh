#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma681/tmp ma681/stores
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2450*1024*1024)) || exit 4
test "$(cat ma679/run.exit)" = 0
export TMPDIR="$r/ma681/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma681/filesystem.txt
(cd ma681/source; go build -trimpath -o ../stock zeros3.go; go test -c -o ../seed.test)>ma681/compile.log 2>&1
sha256sum ma681/stock ma679/zeros3 >ma681/binaries.txt
for family in typebox vuecore;do
 for rep in 1 2;do
  owned="$(mktemp -d "$r/ma681/stores/$family.$rep.XXXXXX")"
  store="$owned/data"
  (cd ma681/source;MA681_MANIFEST="$r/lr337/corpus/$family/manifest.tsv" MA681_STORE="$store" ../seed.test -test.v -test.run '^TestMA681SeedOwnedUpgradeStore$' -test.count=1)>"ma681/$family.$rep.seed.log" 2>&1
  for phase in cold warm upgrade newwarm nocache;do
   case "$phase" in cold|warm) bin="$r/ma681/stock";; *) bin="$r/ma679/zeros3";; esac
   if test "$phase" = nocache;then export ZEROS3_PLAN_CACHE=off;else unset ZEROS3_PLAN_CACHE;fi
   python3 "$r/ma681/timed.py" "ma681/$family.$rep.$phase.time" "ma681/$family.$rep.$phase.json" "ma681/$family.$rep.$phase.log" "$bin" authority optimize -store "$store" -profile archive -order oldest -max-bases 3 -max-depth 4 -candidates 8 -min-saving 0.02
  done
  "$r/ma679/zeros3" verify -deep -store "$store" >"ma681/$family.$rep.proof.log" 2>&1
  case "$owned" in "$r"/ma681/stores/"$family.$rep."*) rm -r -- "$owned";;*) exit 5;;esac
 done
done
