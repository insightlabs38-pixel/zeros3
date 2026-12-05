#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$(cd "${1:?repository clone with pinned DF40 commit}" && pwd)
mkdir -p tmp/{gotmp,control,selected,onnx,models} raw/repro
export GOMAXPROCS="${GOMAXPROCS:-2}" MA85_MODELS="$PWD/tmp/models" MA85_ONNX="$PWD/tmp/onnx" TMPDIR="$PWD/tmp/gotmp"
p=71441eebdf2d614abc7c912fd19a150460d65c1b
git -C "$root" show "$p:zeros3.go" >tmp/control/zeros3.go
echo "c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  tmp/control/zeros3.go"|sha256sum -c -
(cd tmp/control;patch -p1 --batch --fuzz=0 <../../../LR50/patches/capped.patch;patch -p1 --batch --fuzz=0 <../../../MA84/patches/selected-after-lr50.patch)
cp tmp/control/zeros3.go tmp/selected/
(cd tmp/selected;patch -p1 --batch --fuzz=0 <../../patches/selected-after-ma84.patch)
curl -fsSL --max-filesize 4000000 'https://huggingface.co/ggml-org/tiny-llamas/resolve/def3e2dd70df35ecbf6403ea347de4c5977220c1/stories260K.gguf' -o "$MA85_MODELS/story.gguf"
curl -fsSL --max-filesize 3000000 'https://huggingface.co/InftyAI/tiny-random-gpt2/resolve/13ad612/model.safetensors' -o "$MA85_MODELS/gpt2.safetensors"
while IFS=$'\t' read -r id repo rev path sha;do
 curl -fsSL --max-filesize 12000000 "https://huggingface.co/$repo/resolve/$rev/$path" -o "$MA85_ONNX/$id.onnx"
 echo "$sha  $MA85_ONNX/$id.onnx"|sha256sum -c -
done <raw/onnx-provenance.tsv
echo "047bf46455a544931cff6fef14d7910154c56afbc23ab1c5e56a72e69912c04b  $MA85_MODELS/story.gguf" | sha256sum -c -
echo "8111d5afb0715dbf5a31396d31432cb56370ba23f6650a035ea0fc8a20b4e500  $MA85_MODELS/gpt2.safetensors"|sha256sum -c -
for v in control selected;do
 cp code/{layout_test.go,model_audit_test.go} "tmp/$v/"
 (cd "tmp/$v";go test -race -v zeros3.go model_audit_test.go layout_test.go) >"raw/repro/$v.txt"
done
for what in 'width=' 'budget width=';do
  diff -u <(grep "$what" raw/repro/control.txt|cut -d: -f3-) <(grep "$what" raw/repro/selected.txt|cut -d: -f3-)
done
if [ "${MA85_NATIVE:-0}" = 1 ];then
 for v in control selected;do
  cp code/native_test.go "tmp/$v/"
  (cd "tmp/$v";go test -count=1 -v zeros3.go layout_test.go model_audit_test.go native_test.go -run '^TestMA85NativeSigned$') >"raw/repro/native-$v.txt"
 done
fi
if [ "${MA85_BENCH:-0}" = 1 ];then
 mkdir -p tmp/{stream,metadata,range,layout}
 python3 code/variants.py
 export GOMAXPROCS=1 GOGC=100
 for v in control stream metadata range layout;do
    cp code/{layout_test.go,model_audit_test.go} "tmp/$v/"
    (cd "tmp/$v";go test -c zeros3.go layout_test.go model_audit_test.go -o audit.test)
 done
 for r in 1 2 3 4 5;do
    modes="control stream metadata range"; [ "$((r%2))" = 1 ] || modes="range metadata stream control"
    for v in $modes;do
      "tmp/$v/audit.test" -test.run='^$' -test.bench='BenchmarkMA85/' -test.benchmem -test.benchtime=140ms >"raw/bench-$r-$v.txt"
    done
    modes="control layout"; [ "$((r%2))" = 1 ] || modes="layout control"
    for v in $modes;do
      "tmp/$v/audit.test" -test.run='^$' -test.bench='BenchmarkMA85Layout/(gpt2|story|bert)' -test.benchmem -test.benchtime=120ms >"raw/layoutbench-$r-$v.txt"
    done
 done
 python3 code/summarize.py >raw/repro/bench-summary.tsv
fi
