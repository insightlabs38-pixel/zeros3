#!/usr/bin/env bash
set -euo pipefail
mkdir -p /tmp/zs-model5375
get(){
 local name=$1 url=$2 sha=$3 max=$4 file=/tmp/zs-model5375/$1
 if [[ ! -f "$file" ]];then curl -fsSL --retry 2 --max-time 150 --max-filesize "$max" "$url" -o "$file.part";mv "$file.part" "$file";fi
 printf '%s  %s\n' "$sha" "$file"|sha256sum -c -
 stat -c '%n %s' "$file"
}
get bert-tiny.safetensors https://huggingface.co/google/bert_uncased_L-2_H-128_A-2/resolve/12e6feda7b005864b03bd5f7f5b6a7d00f24c82e/model.safetensors 7fb69ad9f6866d8983183c930e33828f326470bf6ad8bbb2ad4ed957a92e9414 20000000
get minilm.safetensors https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2/resolve/985763bc47b1a8e36f2e23b7b79240b3680eec45/model.safetensors 53aa51172d142c89d9012cce15ae4d6cc0ca6895895114379cacb4fab128d9db 95000000
