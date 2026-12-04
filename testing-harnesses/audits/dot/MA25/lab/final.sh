#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
export MA25_FINAL_FLAGS=hint,guardjoin,control,credit,length,snapshot
export PATH="$(dirname "$go"):$PATH"
export GIT_DIR="$(git -C "$repo" rev-parse --absolute-git-dir)"
export ZEROS3_BINCACHE="$PWD/historical"
mkdir -p "$ZEROS3_BINCACHE"
bash native.sh "$repo" "$go" build final stock window slow
bash native.sh "$repo" "$go" slow
bash native.sh "$repo" "$go" qualify stock final
bash native.sh "$repo" "$go" race
"$go" build -trimpath -o final-standalone native-final/zeros3.go >raw/final-standalone.log 2>&1
