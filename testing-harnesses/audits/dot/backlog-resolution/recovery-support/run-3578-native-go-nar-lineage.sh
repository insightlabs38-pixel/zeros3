#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3578/out/qualification.exit;then exit 0;fi
test -f studies/3547/out/qualification.exit && test "$(cat studies/3547/out/qualification.exit)" = 0 || exit 0
if ! test -d "$base/zs-go126-3572/go/src";then
  mkdir -p "$base/zs-go126-3572";curl -fL --retry 2 https://go.dev/dl/go1.26.0.src.tar.gz -o "$base/zs-go126-3572/go1.26.0.src.tar.gz"
  echo "c9132a8a1f6bd2aa4aad1d74b8231d95274950483a4950657ee6c56e6e817790  $base/zs-go126-3572/go1.26.0.src.tar.gz"|sha256sum -c -
  tar -xzf "$base/zs-go126-3572/go1.26.0.src.tar.gz" -C "$base/zs-go126-3572" go/src
fi
# Respect resource headroom; retry later if temporary workspace unavailable.
test "$(df -B1 --output=avail "$TMPDIR"|tail -1)" -ge 700000000 || { echo "insufficient workspace headroom";exit 0; }
w=$(mktemp -d "$TMPDIR/nar-lineage-reference.XXXXXX");trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3547/out/candidate.patch);blob=$(cat studies/3547/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3578 '^TestBacklogNativeGoNARLineage3578$' owner_helpers1467_test.go studies/3578/out
