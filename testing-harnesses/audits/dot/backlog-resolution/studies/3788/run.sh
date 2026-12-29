#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/recover3788.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3490 "$w"
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3490 "$w"
bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3747 "$w"
printf x >>"$w/zs-training3490-a/17-4/state.safetensors"
if bash recovery-support/restore-actual-3780-training-and-3747-wal.sh 3490 "$w" >/dev/null 2>&1;then echo 'wrong existing fixture accepted';exit 1;fi
echo 'wrong existing private fixture refused'
