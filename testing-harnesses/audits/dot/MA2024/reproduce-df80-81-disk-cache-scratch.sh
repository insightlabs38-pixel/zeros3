#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=4074ce8cc838b1dfee37962979978d1adcefa1ea
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/package" "$work/tmp"; export GOTMPDIR="$work/tmp"
mapfile -t root_go < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${root_go[@]}" | tar -x -C "$work/package"
cd "$work/package"; [[ "$(git hash-object zeros3.go)" == 35aa81b3156f777d4d929b35fd3ea93998caff60 ]]
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/MA2024/$1"; }
read_audit df80-81-disk-cache-scratch.patch | patch --batch --fuzz=0 -p1
read_audit ma2024_test.go >ma2024_test.go
git -C "$repo" show "$ref:testing-harnesses/audits/dot/MA2018/audit_ext4_fixture_test.go" >audit_ext4_fixture_test.go
git -C "$repo" show "$ref:testing-harnesses/audits/dot/LR642/lr642_test.go" >lr642_test.go
export MA2024_EXT4="$work/tmp"

printf 'Prepared DF80/DF81 disk-cache-scratch engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
sel='^Test(MA2024(DiskScratchOnDiskParity|DiskWritesScratchExact)|DF23DiskCacheRestart|DF80DiskCacheBoundConcurrentPuts|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=150s .
