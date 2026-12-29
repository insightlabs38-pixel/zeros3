#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
w=$(mktemp -d "$TMPDIR/xz3778.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch >/dev/null;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3771/native.patch >/dev/null;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3777/native.patch >/dev/null)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/3777/out/preflight-engine.txt)"
cat studies/3778/standalone.go.txt >"$w/main.go"
sed -n '/^\/\/ xzStreamLead reverses a validated length-preserving leading filter\./,$p' "$w/zeros3.go" >>"$w/main.go"
go run "$w/main.go" studies/3524/out/producer.json "$base/zs-squashfs3511/bcj3524"
