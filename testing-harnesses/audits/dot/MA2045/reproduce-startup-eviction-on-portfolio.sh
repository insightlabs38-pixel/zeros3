#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
tmp="$(mktemp -d)"; trap 'rm -r -- "$tmp"' EXIT
read_audit MA2036/reproduce-df80-81-complete-exact-remote-portfolio.sh >"$tmp/prepare.sh"
bash "$tmp/prepare.sh" "$repo" "$ref" "$work" --prepare-only
cd "$work/package"
test "$(git hash-object zeros3.go)" = 1953d847c71629f22ccccf0913e07c5709e136af
read_audit MA2045/untracked-eviction-on-combined-portfolio.patch | patch --batch --fuzz=0 -p1
read_audit MA2040/ma2040_test.go >ma2040_test.go
printf 'Prepared combined DF80/DF81 startup-eviction engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
export MA2024_EXT4="$work/tmp" MA2034_EXT4="$work/tmp" MA2035_EXT4="$work/tmp" MA2040_EXT4="$work/tmp" GOTMPDIR="$work/tmp"
sel='^Test(MA2024(DiskScratchOnDiskParity|DiskWritesScratchExact)|MA2034DescriptorStatfs(DiskWriteParity|ClosedHandleFallback)|MA2035(TrackedFileEvictionParity|ReopenedUntrackedVictimOrder)|MA2040(UntrackedEvictionBatchParity|UntrackedRemoveFailureKeepsCharge)|DF23DiskCacheRestart|DF80DiskCacheBoundConcurrentPuts|DF45ProducerIdentity)$'
go test -short -v -run "$sel" -count=1 -timeout=160s .
