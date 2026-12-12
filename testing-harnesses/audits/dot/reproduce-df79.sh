#!/usr/bin/env bash
# Reproduce the selected published DF79 experiment in a new private directory.
set -euo pipefail
usage() { echo "usage: $0 REPO AUDIT_REF WORK_DIR {storage|plain|preset|raw|coverage|combined|verify|parity|authority|verify-all} [--prepare-only]" >&2; exit 2; }
[[ $# == 4 || $# == 5 ]] || usage
repo="$(realpath "$1")"; audit="$2"; work="$(realpath -m "$3")"; mode="$4"; action="${5:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || usage
[[ "$mode" == storage || "$mode" == plain || "$mode" == preset || "$mode" == raw || "$mode" == coverage || "$mode" == combined || "$mode" == verify || "$mode" == parity || "$mode" == authority || "$mode" == verify-all ]] || usage
[[ ! -e "$work" ]] || { echo "work directory already exists" >&2; exit 2; }
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
blob=5823528b8c2670ef6a7b602fae92f91b3bad5fd9
root=testing-harnesses/audits/dot
audit="$(git -C "$repo" rev-parse --verify "$audit^{commit}")"
git -C "$repo" cat-file -e "$base^{commit}"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || { echo "Go 1.27.0 Linux is required" >&2; exit 2; }
mkdir -p "$work/package" "$work/tmp"
read_audit() { git -C "$repo" show "$audit:$root/$1"; }

# All root Go files and module metadata, but no benchmark output history.
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"
test "$(git hash-object zeros3.go)" = "$blob"
tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$work/ssa.tar" -C "$(go env GOROOT)/src/cmd/compile/internal" ssa
printf '%s  %s\n' 78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9 "$work/ssa.tar" | sha256sum -c -
export GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB LR596_CORPUS="$work/ssa.tar"
export GOTMPDIR="$work/tmp"
if [[ "$mode" == authority || "$mode" == verify-all ]]; then
 tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$work/net-http.tar" -C "$(go env GOROOT)/src/net" http
 printf '%s  %s\n' 42eecdc9e366f7445d9c424d6ee785a50f10d87b702264da1239b253fa7bf355 "$work/net-http.tar" | sha256sum -c -
 export MA1889_CORPUS="$work/net-http.tar"
fi
case "$mode" in
 storage)
  read_audit MA1831/df79-reviewed-storage-carry-portfolio.patch | patch --batch --fuzz=0 -p1
  for test in ma1792 ma1802 ma1806 ma1816 ma1818 ma1824 ma1826 ma1827_native ma1827;do
   read_audit "MA1831/${test}_test.go" >"${test}_test.go"
  done
  run='^Test(MA1792TxnConcurrentOwnedBuffers|MA1802ScopedRawStageFit|MA1806BoundedMaintenanceNative|MA1816BatchViewsIdentical|MA1818ScopedRawCarryWorkspace|MA1824ExclusiveOutsideCopiesRetained|MA1826RawVerificationScratch|MA1827LocatorArenaMatches|MA1827NativeLocatorArena|DF20OnlineCompactionShardReadiness|P3_RepackPipelineWritesIdenticalPacks|DF45ProducerIdentity)$'
  ;;
 plain)
  read_audit MA1839/df79-plain-carry-decode-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1839/ma1839_test.go >ma1839_test.go
  run='^Test(MA1839PlainCarryAuthentic|DF47PlainCarry|DF47RawCarry|P3_RepackPipelineWritesIdenticalPacks|DF45ProducerIdentity)$'
  ;;
 combined)
  read_audit MA1851/df79-combined-raw-and-plain-carry.patch | patch --batch --fuzz=0 -p1
  for test in ma1792 ma1802 ma1806 ma1816 ma1818 ma1824 ma1826 ma1827_native ma1827;do
   read_audit "MA1831/${test}_test.go" >"${test}_test.go"
  done
  read_audit MA1855/ma1855_test.go >ma1855_test.go
  read_audit MA1839/ma1839_test.go >ma1839_test.go
  run='^Test(MA1855BorrowedWindowsAcrossOutputs|MA1838RawCapacityBound|MA1839PlainCarryAuthentic|DF47PlainCarry|DF47RawCarry|MA1792TxnConcurrentOwnedBuffers|MA1802ScopedRawStageFit|MA1806BoundedMaintenanceNative|MA1816BatchViewsIdentical|MA1818ScopedRawCarryWorkspace|MA1824ExclusiveOutsideCopiesRetained|MA1826RawVerificationScratch|MA1827LocatorArenaMatches|MA1827NativeLocatorArena|DF20OnlineCompactionShardReadiness|P3_RepackPipelineWritesIdenticalPacks|DF45ProducerIdentity)$'
  ;;
 verify)
  read_audit MA1870/df79-combined-verify-and-sealed-scrub.patch | patch --batch --fuzz=0 -p1
  read_audit MA1869/ma1869_test.go >ma1869_test.go
  read_audit MA1852/ma1852_test.go >ma1852_test.go
  run='^Test(MA1852SizedPhysicalVerify|P1A_VerifyPackExactEquivalentToFull|MA1869DeepPrivateReadAndHeaderBuffers|P4DeepVerifyParallelEqualsSerial|DF55DeepVerifyFewGetsAndExact|DF45ProducerIdentity)$'
  ;;
 parity)
  read_audit MA1880/df79-bounded-parity-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1880/ma1880_test.go >ma1880_test.go
  run='^Test(MA1880ParityExactSizes|Pack_ParityRestoresExactPackAndRefusesMultipleLoss|DF45ProducerIdentity)$'
  ;;
 authority)
  read_audit MA1889/df79-verify-authority-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1889/ma1889_test.go >ma1889_test.go
  run='^Test(MA1889PrivateAuthorityScratch|AuthorityDeltaLifecycleAndReclaim|B5ReconRelayout|DF45ProducerIdentity)$'
  ;;
 verify-all)
  read_audit MA1891/df79-verify-scrub-authority-parity.patch | patch --batch --fuzz=0 -p1
  read_audit MA1889/ma1889_test.go >ma1889_test.go
  read_audit MA1880/ma1880_test.go >ma1880_test.go
  read_audit MA1869/ma1869_test.go >ma1869_test.go
  read_audit MA1852/ma1852_test.go >ma1852_test.go
  run='^Test(MA1889PrivateAuthorityScratch|AuthorityDeltaLifecycleAndReclaim|MA1880ParityExactSizes|Pack_ParityRestoresExactPackAndRefusesMultipleLoss|MA1852SizedPhysicalVerify|MA1869DeepPrivateReadAndHeaderBuffers|DF55DeepVerifyFewGetsAndExact|DF45ProducerIdentity)$'
  ;;
 raw)
  read_audit MA1855/df79-exclusive-hot-serial-and-parallel-stage.patch | patch --batch --fuzz=0 -p1
  read_audit MA1855/ma1855_test.go >ma1855_test.go
  run='^Test(MA1855BorrowedWindowsAcrossOutputs|MA1838RawCapacityBound|P3_RepackPipelineWritesIdenticalPacks|P3_RepackCrashPointsWithPipelinedStaging|Repack_LiveDataSpanningPacksAndMultipleOutputs|DF45ProducerIdentity)$'
  ;;
 coverage)
  read_audit MA1850/df79-dictionary-cover-groups.patch | patch --batch --fuzz=0 -p1
  read_audit MA1850/ma1850_test.go >ma1850_test.go
  run='^Test(MA1850MixedCoverageBucket|MA1847CoverBoundaries|DF47PresetKeep|DF47KeepRefusedForDeletedBytes|DF45ProducerIdentity)$'
  ;;
 preset)
  read_audit MA1837/bitmap_generator.py >"$work/bitmap.py"
  read_audit MA1837/group_generator.py >"$work/group.py"
  python3 "$work/bitmap.py" zeros3.go
  python3 "$work/group.py" zeros3.go
  read_audit MA1840/ma1840_test.go >ma1840_test.go
  gofmt -w zeros3.go
  run='^TestMA1840NativePresetCoverage$'
  ;;
esac
if [[ "$action" == --prepare-only ]]; then printf 'Prepared %s at %s\n' "$mode" "$PWD"; exit 0; fi
go test -short -v -count=1 -run "$run" -timeout=180s . | tee "$work/focused.log"
