#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma590";p="$d/ma585"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data" MA522_DATA="$d/ma522/data" MA550_DATA="$d/ma550/data"
go="$d/toolchain/go/bin/go"
for k in base native;do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$p/native/." "$o/$k/"
 cp "$o/code/ma590_native_page_projection_linux_test.go" "$o/$k/"
done
cd "$o/base";sha256sum -c "$p/raw/source.sha256"
cd "$o/native"
# Restore the written test privately: the worktrees currently share inodes.
cp "$o/code/ma493_header_memo_test.go" ma493.independent;mv ma493.independent ma493_header_memo_test.go
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index "$o/code/ma590-compact-checked-page-replay.patch"
 sha256sum -c "$o/raw/pinned-pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
 sha256sum zeros3.go >"$o/raw/source.sha256"
fi
for k in base native;do cd "$o/$k";"$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1;done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for k in base native;do mkdir -p "$o/raw/$k"; done
for i in 0 1;do
 order=(base native alias)
 if test "$i" = 1;then order=(alias native base);fi
 for k in "${order[@]}";do
  v="$k";test "$k" != alias || v=base
  cd "$o/$v";mkdir -p "$o/raw/$k"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/raw/$v.test" -test.run '^TestMA590NativePageProjection$' -test.v -test.count=1 >"$o/raw/$k/pin-${cpus[i]}.log" 2>&1
 done
done
for k in base native alias;do python3 "$o/code/summarize.py" "$o/raw/$k">"$o/raw/$k.tsv";done

cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA493MemoScope|TestMA486RecipeIdentity|TestDF45ProducerIdentity|TestC2StructuredDeltaBasesUseNativeRanges)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
