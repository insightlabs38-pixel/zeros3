#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 || $# == 5 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {manifest|retained|sort|reader|vectors|combined} [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"; action="${5:-run}"
case "$mode" in manifest|retained|sort|reader|vectors|combined) ;; *) exit 2 ;; esac
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/package" "$work/tmp"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"; test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
case "$mode" in
 combined)
  read_audit MA1975/df79-combined-exact-bundle-metadata.patch | patch --batch --fuzz=0 -p1
  for n in 1968 1970 1971; do read_audit MA$n/ma${n}_test.go >ma${n}_test.go; done
  run='^Test(MA1968BundleScratchAcrossCodecs|MA1970ExactBundleSortAndGuards|MA1971RetainedBundlePlanOwnership|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ExportIsDeterministicAndAtomic|ImportUsesGroupedCASPublication)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ExportDeterministicAndIndependentOfPhysicalRepresentation|ImportUsesGroupedCASPublication)|RepBundleBackfillFullDeltaAndReuse|DF45ProducerIdentity)$'
  ;;
 manifest)
  read_audit MA1965/df79-single-validate-bundle-manifests.patch | patch --batch --fuzz=0 -p1
  run='^Test(Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ExportIsDeterministicAndAtomic)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ExportDeterministicAndIndependentOfPhysicalRepresentation)|RepBundleBackfillFullDeltaAndReuse|DF45ProducerIdentity)$'
  ;;
 vectors)
  read_audit MA1976/df79-reuse-verified-archive-copy-vectors.patch | patch --batch --fuzz=0 -p1
  read_audit MA1976/ma1976_test.go >ma1976_test.go
  run='^Test(MA1976RepeatedBundleManifestVectors|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ImportUsesGroupedCASPublication)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ImportUsesGroupedCASPublication)|DF45ProducerIdentity)$'
  ;;
 reader)
  read_audit MA1968/df79-bounded-bundle-reader-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1968/ma1968_test.go >ma1968_test.go
  run='^Test(MA1968BundleScratchAcrossCodecs|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ImportUsesGroupedCASPublication)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ImportUsesGroupedCASPublication)|DF45ProducerIdentity)$'
  ;;
 sort)
  read_audit MA1970/df79-guarded-bundle-digest-partition.patch | patch --batch --fuzz=0 -p1
  read_audit MA1970/ma1970_test.go >ma1970_test.go
  run='^Test(MA1970ExactBundleSortAndGuards|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ImportUsesGroupedCASPublication)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ImportUsesGroupedCASPublication)|DF45ProducerIdentity)$'
  ;;
 retained)
  read_audit MA1971/df79-compact-retained-bundle-inventories.patch | patch --batch --fuzz=0 -p1
  read_audit MA1971/ma1971_test.go >ma1971_test.go
  run='^Test(MA1971RetainedBundlePlanOwnership|Bundle_(RoundTripPreservesIdentityAndDeduplicates|ExportIndependentOfPhysicalRepresentation|ImportUsesGroupedCASPublication)|BundleDelta_(ExportImportRestoresTargetOverBase|SemanticsMetadataNewObjectsDeletesAndSameSnapshot|ImportUsesGroupedCASPublication)|DF45ProducerIdentity)$'
  ;;
esac
printf 'Prepared %s engine blob %s\n' "$mode" "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
go test -short -v -run "$run" -count=1 -timeout=150s .
