#!/usr/bin/env bash
# Needs Go (stdlib only), curl, patch, Python and an LR50 fixture set.
set -euo pipefail
cd "$(dirname "$0")/.."
base=$(cd "${1:?absolute ZeroS3 git clone path}" && pwd)
export MA84_FIXTURES=$(cd "${2:?LR50 scratch native fixture directory}" && pwd)
meta=$(cd "${3:?LR47 scratch corpus with raw .header.json files}" && pwd)
mkdir -p tmp/{gotmp,models,control,selected} raw/repro
export MA84_MODELS="$PWD/tmp/models" TMPDIR="$PWD/tmp/gotmp"
export GOMAXPROCS="${GOMAXPROCS:-2}"
p=71441eebdf2d614abc7c912fd19a150460d65c1b
git -C "$base" show "$p:zeros3.go" >tmp/control/zeros3.go
echo "c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  tmp/control/zeros3.go"|sha256sum -c -
(cd tmp/control;patch -p1 --batch --fuzz=0 <../../../LR50/patches/capped.patch)
cp tmp/control/zeros3.go tmp/selected/
(cd tmp/selected;patch -p1 --batch --fuzz=0 <../../patches/selected-after-lr50.patch)
curl -fsSL --max-filesize 4000000 'https://huggingface.co/ggml-org/tiny-llamas/resolve/def3e2dd70df35ecbf6403ea347de4c5977220c1/stories260K.gguf' -o "$MA84_MODELS/story.gguf"
curl -fsSL --max-filesize 3000000 'https://huggingface.co/InftyAI/tiny-random-gpt2/resolve/13ad612/model.safetensors' -o "$MA84_MODELS/gpt2.safetensors"
curl -fsSL --range 0-16777215 --max-filesize 16777216 'https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/9217f5db79a29953eb74d5343926648285ec7e67/qwen2.5-0.5b-instruct-q4_k_m.gguf?download=true' -o "$MA84_MODELS/qwen.header"
printf '491400032\n' > "$MA84_MODELS/qwen.header.size"
sha256sum -c raw/primary-models.sha256
python3 code/model-fixtures.py "$meta" "$MA84_MODELS"
for v in control selected; do
 cp code/{parity_test.go,model_test.go} "tmp/$v/"
 if [ "$v" = selected ];then cp code/short_test.go "tmp/$v/";fi
 (cd "tmp/$v";go test -race -v zeros3.go *_test.go) >"raw/repro/$v.txt"
done
diff -u <(sed -n 's/^.*model \(.*output=[0-9a-f]*\) read=.*$/\1/p' raw/repro/control.txt) <(sed -n 's/^.*model \(.*output=[0-9a-f]*\) read=.*$/\1/p' raw/repro/selected.txt)
