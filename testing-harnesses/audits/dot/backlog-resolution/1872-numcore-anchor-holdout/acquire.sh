#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p data
curl -fsSL --max-time 120 --max-filesize 9928552 'https://huggingface.co/tiny-random/deepseek-v3.1/resolve/0cf9bd470b172f88a1f8fbb4fac99b7e938cf3b2/model.safetensors' -o data/deepseek-v3.1-tiny.safetensors
printf '5d0260eb708d0e3cd43e4b374eb0df160a0032948f72bbec48782bd7aae59e1e  data/deepseek-v3.1-tiny.safetensors\n' | sha256sum -c -
curl -fsSL --max-time 90 --max-filesize 8785464 'https://huggingface.co/yujiepan/deepseek-v3-tiny-random/resolve/cc35c93ec8328de7650c3d86a2a316d1d58cde02/model.safetensors' -o data/deepseek-v3-797.safetensors
printf '13cc050b5806e2718d01551302a49cabed2e156c822700679f44f6b5fad50fef  data/deepseek-v3-797.safetensors\n' | sha256sum -c -
