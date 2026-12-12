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
export GOTMPDIR="$work/tmp" MA2009_EXT4="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"; test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
read_audit MA2009/df79-exact-compact-remote-index-projection.patch | patch --batch --fuzz=0 -p1
read_audit MA2009/ma2009_test.go >ma2009_test.go
read_audit MA2009/ma2009_stock_test.go >ma2009_stock_test.go
printf 'Prepared compact remote-index engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
sel='^Test(MA2009RemoteIndexProjectionExact|DF22RemoteOffloadReadRecallCollect|DF23(RemoteSpanRaw|RemoteSpanBlocked|DiskCacheRestart)|DF33RemoteIndexCitedDict|DF38BundleRetainedWhole|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s .
