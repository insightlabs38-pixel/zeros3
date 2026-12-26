#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p data
cp SHA256SUMS data/
cd data
base='https://huggingface.co/ggml-org/tiny-llamas/resolve/99dd1a73db5a37100bd4ae633f4cfce6560e1567'
for n in stories15M.gguf stories15M-q4_0.gguf stories15M-q8_0.gguf; do
  curl -fsSL --max-time 180 --max-filesize 105000000 "$base/$n" -o "$n"
done
sha256sum -c SHA256SUMS
