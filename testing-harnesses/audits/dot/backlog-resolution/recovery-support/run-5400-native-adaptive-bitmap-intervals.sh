#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5400/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5400="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(git hash-object owner235/zeros3.go)" = 1baf52aba7b0f17a40d9b176629462465becff13
printf 'f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69  owner235/zeros3.go\n'|sha256sum -c -
mkdir -p owner4406
if [[ ! -f owner4406/zeros3.go ]];then cp owner235/zeros3.go owner4406/zeros3.go;(cd owner4406;patch --fuzz=0 -p1 <"$r/studies/5400/out/parent4406.patch");fi
test "$(git hash-object owner4406/zeros3.go)" = 61f191b6e7a13c743aa8d07c506dffa71f536895
printf '144911f50f6386c5c3d672b219f337f1ede4b58865f4fed0f14417af134980c8  owner4406/zeros3.go\n'|sha256sum -c -
export PATH=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH;test "$(go version)" = "go version go1.27.0 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner4406/zeros3.go 61f191b6e7a13c743aa8d07c506dffa71f536895 studies/5400 '^TestAdaptiveGRIBIntervalView5400$|^TestGRIBIntervalBoundaries5400$' studies/5400/producer_guard235_test.go owner_helpers1467_test.go "$out"
