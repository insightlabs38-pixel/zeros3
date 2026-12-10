#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p fixtures
root=https://huggingface.co/EleutherAI/pythia-14m
while read -r step pin; do
 [[ "$step" =~ ^[0-9]+$ && "$pin" =~ ^[0-9a-f]{40}$ ]]
 target="fixtures/step$step.safetensors"
 expected=$(awk -v name="$target" '$2==name{print $1}' raw/input-pins.txt)
 [[ "$expected" =~ ^[0-9a-f]{64}$ ]]
 if ! printf '%s  %s\n' "$expected" "$target" | sha256sum -c --status 2>/dev/null; then
  curl -fLsS --connect-timeout 10 --max-time 120 --max-filesize 30000000 --retry 2 "$root/resolve/$pin/model.safetensors" >"$target.tmp"
  printf '%s  %s\n' "$expected" "$target.tmp" | sha256sum -c
  mv "$target.tmp" "$target"
 fi
done < raw/revisions.txt
sha256sum -c raw/input-pins.txt
