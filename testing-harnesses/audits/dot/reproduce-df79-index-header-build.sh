#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/package" "$work/tmp"
export GOTMPDIR="$work/tmp" MA2007_EXT4="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"; test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
read_audit MA2007/df79-verified-remote-index-header-reuse.patch | patch --batch --fuzz=0 -p1
read_audit MA2007/ma2007_test.go >ma2007_test.go
read_audit MA2007/ma2007_stock_test.go >ma2007_stock_test.go
printf 'Prepared remote-index builder engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
sel='^Test(MA2007BuildRemoteIndexOutputParity|DF22RemoteOffloadReadRecallCollect|DF23(RemoteSpanRaw|RemoteSpanBlocked|DiskCacheRestart|RebalanceRecodeOffload)|DF38BundleRetainedWhole|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s .
