#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3631/out/qualification.exit;then exit 0;fi
if ! test -f "$base/zs-bcj-cross3618/gofmt-arm64-a";then bash studies/3618/producer.sh;fi
if ! test -d "$base/zs-go126-3572/go/src";then
 mkdir -p "$base/zs-go126-3572";curl -fL --retry 2 https://go.dev/dl/go1.26.0.src.tar.gz -o "$base/zs-go126-3572/go1.26.0.src.tar.gz"
 echo "c9132a8a1f6bd2aa4aad1d74b8231d95274950483a4950657ee6c56e6e817790  $base/zs-go126-3572/go1.26.0.src.tar.gz"|sha256sum -c -
 tar -xzf "$base/zs-go126-3572/go1.26.0.src.tar.gz" -C "$base/zs-go126-3572" go/src
fi
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3631 '^TestBacklogLegacyTranslationBoundary3631$' owner_helpers1467_test.go studies/3631/out
