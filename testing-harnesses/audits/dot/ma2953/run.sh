#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD"; d="$(dirname "$r")"
grep -q 'MA2951 complete signed=48' ma2952/raw/byte-proof.txt
test -s ma2952/raw/build-artifacts.txt
exec 9>native-stage-0329.lock; flock -w 3600 9
test ! -f ma2953/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2953/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0 ZEROS3_CHUNK_CACHE_MIB=0
bash ma2884/upstream-overlay.sh
owner="$r/ma2884/upstream/zeros3.go"
test "$(git hash-object "$owner")" = 95cb6df0d13e450dc925e13f1a1676e4a137261c
for arm in control portfolio;do
 case "$arm" in
 control) stage=ma2931; patchname=sealed-df91-authority-maintenance-bundle.patch;;
 portfolio) stage=ma2952; patchname=sealed-df91-authority-performance-portfolio.patch;;
 esac
 x="$r/ma2953/src/$arm"
 mkdir -p "$x"
 ln -sf "$r"/ma2729/src/{go.mod,zeros3*_test.go} "$x/"
 while read -r h f;do if [[ "$f" != zeros3.go ]];then ln -sfn "$r/ma2884/upstream/$f" "$x/$f";fi;done <ma2884/upstream-root.git-blobs
 cp "$owner" "$x/zeros3.go"
 patch --batch --fuzz=0 "$x/zeros3.go" <"$r/$stage/$patchname"
 test "$(git hash-object "$x/zeros3.go")" = "$(cat "$r/$stage/raw/engine.blob")"
 cp "$r/ma2953/compact_test.go" "$x/compact_test.go"
 out="$r/ma2953/tmp/$arm.test"
 if [[ ! -s "$out" ]];then rm -f "$r/ma2953/raw/$arm.log.$arm.sha256";fi
 (cd "$x"; export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go compact_test.go)"; run_phase "$arm" "$r/ma2953/raw/$arm.log" go test -c -o "$out")
done
cd ma2953
export AUDIT_INPUT_KEY="$(sha256sum tmp/{control,portfolio}.test);$GOMAXPROCS"
export MA2953_ROOT="$r/ma2953/tmp/native-fixture"
mkdir -p "$MA2953_ROOT"
if [[ ! -s raw/seed.log.seed.sha256 ]];then
 rm -rf -- "$MA2953_ROOT/seed" "$MA2953_ROOT/deletion-seed"
 run_phase seed raw/seed.log env MA2953_ACTION=seed tmp/control.test -test.v -test.run '^TestMA2953PortfolioRepack$' -test.timeout=540s
fi
test -d "$MA2953_ROOT/seed" && test -d "$MA2953_ROOT/deletion-seed"
grep -q 'MA2953 seed complete' raw/seed.log
for lane in all-live partial;do
 for pair in {0..6};do
  for order in 0 1;do
   if (( (pair+order)%2 ));then arm=portfolio;else arm=control;fi
   file="pair-$lane-$pair-$arm"
   run_phase "$file" "raw/$file.log" env MA2953_ACTION=paired MA2953_LANE="$lane" MA2953_PAIR="$pair" MA2953_ARM="$arm" "tmp/$arm.test" -test.v -test.run '^TestMA2953PortfolioRepack$' -test.timeout=160s
  done
 done
done
python3 compare.py >raw/result.json
printf '0\n' >run.exit
