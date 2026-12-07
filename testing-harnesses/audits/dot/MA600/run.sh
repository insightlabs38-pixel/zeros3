#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma600";p="$o/code"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export MA522_DATA="$r/parquet-recovery/ma522" MA550_DATA="$r/parquet-recovery/ma550" MA492_DATA="$o/har"
cmp "$r/parquet-recovery/ma550.tsv" "$r/overlays/MA550/catalogs.tsv"
(cd "$MA522_DATA";sha256sum -c "$r/overlays/MA522/dictionary-input.sha256")
if ! test -s "$o/har/har-561-uncompressed.parquet";then
 tmp=$(mktemp -d);trap 'rm -rf -- "$tmp"' EXIT
 wheel="$r/parquet-recovery/duckdb-1.4.4-cp312-cp312-manylinux_2_26_x86_64.manylinux_2_28_x86_64.whl"
 printf '%s  %s\n' b297eff642503fd435a9de5a9cb7db4eccb6f61d61a55b30d2636023f149855f "$wheel"|sha256sum -c
 python3 -m pip install --no-index --no-deps --target "$tmp" "$wheel" >"$o/har-pip.log" 2>&1
 PYTHONPATH="$tmp" python3 "$r/overlays/MA492/code/write_har_duckdb.py" "$r/lr294/uci-har.zip" "$o/har" >"$o/har-generation.log"
fi
(cd "$MA492_DATA";sha256sum -c "$r/overlays/MA492/raw/parquet.sha256")
for v in base native;do
 mkdir -p "$o/$v";test -s "$o/$v/zeros3.go"||cp -al "$r/retire-resume/reserve/." "$o/$v/"
 cd "$o/$v";cp "$r/retire-resume/reserve/zeros3.go" one.go.tmp;mv one.go.tmp zeros3.go
 cp "$p/ma590_native_page_projection_linux_test.go" "$p/ma601_signed_linux_test.go" .
 if test "$v" = native;then
  git apply --no-index "$p/ma590-compact-checked-page-replay.patch"
  sha256sum -c "$o/pinned-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 else
  echo 'f4ab6c88a3e544ea241334bc60b19dfcad6b46353e2f00b356c48ca8d4b22e38  zeros3.go'|sha256sum -c
 fi
 sha256sum zeros3.go >"$o/$v.source.sha256"
 go test -c -o "$o/$v.test" >"$o/$v.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;cd "$o/$v";mkdir -p "$o/parse-$a"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.run '^TestMA590NativePageProjection$' -test.v -test.count=1 >"$o/parse-$a/pin-${cpus[i]}.log" 2>&1
 done
done
for a in base native alias;do python3 "$p/summarize.py" "$o/parse-$a" >"$o/parse-$a.tsv";done
for i in 0 1;do
 log="$o/panel-$i";mkdir -p "$log"
 order=(base native alias alias native base);if test "$i" = 1;then order=(alias native base base native alias);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=2 taskset -c "${cpus[0]},${cpus[1]}" "$o/$v.test" -test.run '^TestMA601ConcurrentSignedRecipe$' -test.v -test.count=1 >>"$log/$a.log" 2>&1
 done
 python3 "$p/signed-summarize.py" "$log" >"$log/summary.tsv"
done
cd "$o/native"
"$o/native.test" -test.run '^(TestC2StructuredDeltaBasesUseNativeRanges|TestDF45ProducerIdentity|TestDF49Graph.*|TestE2E_FullLifecycle)$' -test.v -test.count=1 >"$o/scoped.log" 2>&1
