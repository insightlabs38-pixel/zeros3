#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=4074ce8cc838b1dfee37962979978d1adcefa1ea
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/package" "$work/tmp"
export GOTMPDIR="$work/tmp" MA2012_EXT4="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"; test "$(git hash-object zeros3.go)" = 35aa81b3156f777d4d929b35fd3ea93998caff60
read_audit MA2036/df80-81-complete-exact-remote-portfolio.patch | patch --batch --fuzz=0 -p1
read_audit MA2011/ma1998_projection_test.go >ma1998_test.go
for n in 1982 1987 1988; do
 read_audit MA$n/ma${n}_test.go >ma${n}_test.go
done
for n in 2007 2009; do
 read_audit MA$n/ma${n}_test.go >ma${n}_test.go
 read_audit MA$n/ma${n}_stock_test.go >ma${n}_stock_test.go
done
for n in 2019 2024 2034 2035; do
  read_audit MA$n/ma${n}_test.go >ma${n}_test.go
done
read_audit MA2036/ma2019_drain_test.go.txt >ma2019_test.go
read_audit MA2018/audit_ext4_fixture_test.go >audit_ext4_fixture_test.go
read_audit LR642/lr642_test.go >lr642_test.go
export MA2024_EXT4="$work/tmp" MA2034_EXT4="$work/tmp" MA2035_EXT4="$work/tmp"
printf 'Prepared DF80/DF81 audit portfolio engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
sel='^Test(MA1982CaptureCopySharedSparseWorkspace|MA1987RemoteTailBoundedExact|MA1988BackupImageSequentialVerify|MA1998RemoteReadIndex(BudgetAndRecency|ParallelIdentity)|MA2007BuildRemoteIndexOutputParity|MA2009RemoteIndexProjectionExact|DF22RemoteOffloadReadRecallCollect|DF23(RemoteSpanRaw|RemoteSpanBlocked|DiskCacheRestart)|DF33RemoteIndexCitedDict|DF38BundleRetainedWhole|DF80(RecallConcurrentAndSpace|DiskCacheBoundConcurrentPuts)|DF45ProducerIdentity|MA2019DryRecallSelectionExact|MA2024(DiskScratchOnDiskParity|DiskWritesScratchExact)|MA2034DescriptorStatfs(DiskWriteParity|ClosedHandleFallback)|MA2035(TrackedFileEvictionParity|ReopenedUntrackedVictimOrder))$'
go test -short -v -run "$sel" -count=1 -timeout=220s .
