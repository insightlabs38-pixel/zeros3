#!/usr/bin/env bash
# Reproduce one independently qualified DF79 similarity index patch.
set -euo pipefail
usage(){ echo "usage: $0 REPO AUDIT_REF FRESH_WORK {sketch|sketch-zero|tombstone-read|tombstone-write|tombstone-io|metadata|query|metadata-query} [--prepare-only]" >&2; exit 2; }
[[ $# == 4 || $# == 5 ]] || usage
repo="$(realpath "$1")"; audit="$2"; work="$(realpath -m "$3")"; mode="$4"; action="${5:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || usage
case "$mode" in sketch|sketch-zero|tombstone-read|tombstone-write|tombstone-io|metadata|query|metadata-query) ;; *) usage ;; esac
[[ ! -e "$work" ]] || { echo "work directory already exists" >&2; exit 2; }
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
blob=5823528b8c2670ef6a7b602fae92f91b3bad5fd9
audit="$(git -C "$repo" rev-parse --verify "$audit^{commit}")"
git -C "$repo" cat-file -e "$base^{commit}"
export GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || { echo "Go 1.27.0 Linux is required" >&2; exit 2; }
mkdir -p "$work/package" "$work/tmp"
export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$audit:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/package"
cd "$work/package"
test "$(git hash-object zeros3.go)" = "$blob"
case "$mode" in
 sketch)
  read_audit MA1907/df79-exact-multichain-similarity-sketch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1907/ma1903_test.go >ma1903_test.go
  read_audit MA1907/ma1904_test.go >ma1904_test.go
  tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$work/net-http.tar" -C "$(go env GOROOT)/src/net" http
  tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$work/stdlib-extra.tar" -C "$(go env GOROOT)/src" archive compress encoding
  printf '%s  %s\n' 42eecdc9e366f7445d9c424d6ee785a50f10d87b702264da1239b253fa7bf355 "$work/net-http.tar" 4b522e40fa52f5a0dc5533e844a7dc0b4916bf63c512e1024ae6b55e96b0e1dc "$work/stdlib-extra.tar" | sha256sum -c -
  export MA1907_STREAM_CORPUS="$work/net-http.tar" MA1907_STAGE_CORPUS="$work/stdlib-extra.tar"
  run='^Test(MA1903ExactSketchChains|MA1904SketchStageHoldout|AuthoritySimilarityStage|AuthoritySimilarityIndexedCandidatesScopeAndFallback|AuthoritySimilarityOneTargetUsesPriorGeneration|DF45ProducerIdentity)$'
  ;;
 sketch-zero)
  read_audit MA1926/df79-exact-sketch-with-zero-span-skip.patch | patch --batch --fuzz=0 -p1
  read_audit MA1926/ma1926_test.go >ma1926_test.go
  tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$work/stdlib-extra.tar" -C "$(go env GOROOT)/src" archive compress encoding
  printf '%s  %s\n' 4b522e40fa52f5a0dc5533e844a7dc0b4916bf63c512e1024ae6b55e96b0e1dc "$work/stdlib-extra.tar" | sha256sum -c -
  export MA1926_CORPUS="$work/stdlib-extra.tar"
  run='^Test(MA1926ZeroSpanShortReadBoundaries|MA1926ZeroSpanStageExact|AuthoritySimilarityStage|AuthoritySimilarityIndexedCandidatesScopeAndFallback|AuthoritySimilarityOneTargetUsesPriorGeneration|DF45ProducerIdentity)$'
  ;;
 tombstone-read)
  read_audit MA1905/df79-ma55-streamed-similarity-tombstones.patch | patch --batch --fuzz=0 -p1
  read_audit MA1905/ma1905_test.go >ma1905_test.go
  run='^Test(MA1905SimilarityTombstoneExact|AuthoritySimilarityRefresh|AuthoritySimilaritySnapshotPinsAndReactivation|AuthoritySimilarityCompaction|DF45ProducerIdentity)$'
  ;;
 tombstone-write)
  read_audit MA1906/df79-bounded-tombstone-write-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1906/ma1906_test.go >ma1906_test.go
  run='^Test(MA1906DurableSimilarityWriteExact|AuthoritySimilarityRefresh|AuthoritySimilarityPublicationRecovery|AuthoritySimilarityCompaction|DF45ProducerIdentity)$'
  ;;
 metadata-query)
  read_audit MA1959/df79-combined-similarity-metadata-and-query.patch | patch --batch --fuzz=0 -p1
  read_audit MA1905/ma1905_test.go >ma1905_test.go
  read_audit MA1906/ma1906_test.go >ma1906_test.go
  read_audit MA1917/ma1917_test.go >ma1917_test.go
  read_audit MA1922/ma1922_test.go >ma1922_test.go
  read_audit MA1931/ma1929_test.go >ma1929_test.go
  read_audit MA1931/ma1930_test.go >ma1930_test.go
  read_audit MA1945/ma1945_test.go >ma1945_test.go
  run='^Test(MA1905SimilarityTombstoneExact|MA1906DurableSimilarityWriteExact|MA1917CatalogBatchingExact|MA1922CatalogVerifyScratchExact|MA1931FreshQueryProofExact|MA1931FullGenerationProofExact|AuthoritySimilarityQueryBoundsResidentDirectories|AuthoritySimilarityRefresh|AuthoritySimilarityPublicationRecovery|AuthoritySimilarityCompaction|MA1945PostingScratchOwnership|AuthoritySimilarityHotPostingsRetainOlderScopedBase|AuthoritySimilarityOneTargetUsesPriorGeneration|AuthoritySimilarityUsesScopedAliasForIndexedDiscovery|DF45ProducerIdentity)$'
  ;;
 query)
  read_audit MA1945/df79-owned-target-posting-scratch.patch | patch --batch --fuzz=0 -p1
  read_audit MA1945/ma1945_test.go >ma1945_test.go
  run='^Test(MA1945PostingScratchOwnership|C15SimilarityRunGeometry|AuthoritySimilarity(RunLookup|HotPostingsAcrossRuns|HotPostingsRetainOlderScopedBase|IndexedCandidatesScopeAndFallback|QueryBoundsResidentDirectories|Compaction|Refresh|OneTargetUsesPriorGeneration|UsesScopedAliasForIndexedDiscovery)|DF45ProducerIdentity)$'
  ;;
 metadata)
  read_audit MA1932/df79-reviewed-similarity-metadata-portfolio.patch | patch --batch --fuzz=0 -p1
  read_audit MA1905/ma1905_test.go >ma1905_test.go
  read_audit MA1906/ma1906_test.go >ma1906_test.go
  read_audit MA1917/ma1917_test.go >ma1917_test.go
  read_audit MA1922/ma1922_test.go >ma1922_test.go
  read_audit MA1931/ma1929_test.go >ma1929_test.go
  read_audit MA1931/ma1930_test.go >ma1930_test.go
  run='^Test(MA1905SimilarityTombstoneExact|MA1906DurableSimilarityWriteExact|MA1917CatalogBatchingExact|MA1922CatalogVerifyScratchExact|MA1931FreshQueryProofExact|MA1931FullGenerationProofExact|AuthoritySimilarityQueryBoundsResidentDirectories|AuthoritySimilarityRefresh|AuthoritySimilarityPublicationRecovery|AuthoritySimilarityCompaction|DF45ProducerIdentity)$'
  ;;
 tombstone-io)
  read_audit MA1911/df79-combined-similarity-tombstone-io.patch | patch --batch --fuzz=0 -p1
  read_audit MA1905/ma1905_test.go >ma1905_test.go
  read_audit MA1906/ma1906_test.go >ma1906_test.go
  run='^Test(MA1905SimilarityTombstoneExact|MA1906DurableSimilarityWriteExact|AuthoritySimilarityRefresh|AuthoritySimilarityPublicationRecovery|AuthoritySimilaritySnapshotPinsAndReactivation|AuthoritySimilarityCompaction|DF45ProducerIdentity)$'
  ;;
esac
printf 'Prepared %s engine blob %s\n' "$mode" "$(git hash-object zeros3.go)"
if [[ "$action" == --prepare-only ]];then exit 0;fi
go test -short -v -count=1 -run "$run" -timeout=180s . | tee "$work/focused.log"
