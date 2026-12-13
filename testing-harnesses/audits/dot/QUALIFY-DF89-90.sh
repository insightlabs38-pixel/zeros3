#!/usr/bin/env bash
# Verify an audit patch stack in a disposable directory, never in a checkout.
set -euo pipefail
audit_root="$(cd "$(dirname "$0")"; pwd)"
owner=690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd
oldpeer=6762d03be4bd96922dec9a9944251932a2731427
mode=sealed
usage() {
  printf 'Usage: bash %s <zeros3-git-checkout> <archive-dir> [sealed|bundle|cold|projection]\n' "$0"
  printf '       bash %s --source-only <exact-owner-zeros3.go> [sealed|bundle|cold|projection]\n' "$0"
  printf '       bash %s --materialized <exact-root-dir> <pre-projection-zeros3.go> <archive-dir> [sealed|bundle|cold|projection]\n' "$0"
}
kind=checkout
if [[ ${1:-} == --materialized ]];then
  [[ $# == 4 || $# == 5 ]] || { usage >&2;exit 2; }
  kind=materialized
  pinned="$(cd "$2";pwd)"
  pre_source="$(realpath "$3")"
  fixture_arg="$4"
  mode="${5:-sealed}"
else
  [[ $# == 2 || $# == 3 ]] || { usage >&2;exit 2; }
  [[ $1 != --source-only ]] || kind=source
  fixture_arg="$2"
  mode="${3:-sealed}"
fi
case "$mode" in sealed|bundle|cold|projection) :;; *) usage >&2;exit 2;;esac
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp"/{src,older/dense-src,older/pre-src}
src="$tmp/src"
first="$tmp/owner.go"
if [[ "$kind" == source ]];then
  cp -- "$2" "$first"
elif [[ "$kind" == materialized ]];then
  cp -- "$pinned/zeros3.go" "$first"
else
  checkout="$(cd "$1";pwd)"
  git -C "$checkout" show "$owner:zeros3.go" >"$first"
fi
hash() {
  local actual
  actual="$(git hash-object -- "$1")"
  if [[ "$actual" != "$2" ]];then
    printf 'Wrong blob: %s, expected %s, got %s\n' "$1" "$2" "$actual" >&2; exit 3
  fi
}
hash "$first" fdb3c553890488ad1c9da2f38c94a96513e60944
cp "$first" "$src/zeros3.go"
apply() { patch --batch --forward --fuzz=0 "$src/zeros3.go" <"$audit_root/$1";hash "$src/zeros3.go" "$2"; }
apply ma2667/df89-df90-reviewed-audit-overlay.patch 40d7acc3f55b9286b34db09e0e532ff48fba8462
apply ma2676/df89-df90-bounded-memory-addon.patch 54f01f573f2c01c3208f668510d04d474c40e26a
cp "$src/zeros3.go" "$tmp/older/dense-src/zeros3.go"
apply ma2682/df89-df90-replay-and-sparse-projection-addon.patch f49307ea8eff969b10a2042093dfc12e7f6a265d
case "$mode" in
  bundle)
    [[ -s "$audit_root/ma2700/replay-addon-manifests-and-delta.patch" && -s "$audit_root/ma2700/raw/engine.blob" ]] || {
      printf 'The bundle add-on is not present at this audit revision. Use sealed.\n' >&2;exit 4;
    }
    apply ma2700/replay-addon-manifests-and-delta.patch "$(cat "$audit_root/ma2700/raw/engine.blob")";;
  cold|projection)
    apply ma2695/cold-projection-typed-scope-add-on.patch "$(cat "$audit_root/ma2695/raw/engine.blob")"
    if [[ "$mode" == projection ]];then
      apply ma2704/cold-and-small-leaf-projection-add-on.patch "$(cat "$audit_root/ma2704/raw/engine.blob")"
    fi;;
esac
printf 'Verified %s engine blob %s\n' "$mode" "$(git hash-object -- "$src/zeros3.go")"
if [[ "$kind" == source ]];then exit 0;fi
fixtures="$(cd "$fixture_arg";pwd)"
cd "$fixtures"
sha256sum --check --strict <<'HASHES'
879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4  curl-8.24.0.tar.gz
5f5ec0f2ca66b77bbf283279d2970b8dcf80d0423add634a9046f193aaf286ef  cmake-4.3.6.tar.gz
HASHES
# Copy only tracked root Go source/tests from the exact pin. Never use the
# caller's working-tree copies, or follow symlinks in that checkout.
if [[ "$kind" == checkout ]];then
  while IFS= read -r -d '' f; do
    case "$f" in
      zeros3.go) :;;
      go.mod|go.sum|*.go) git -C "$checkout" show "$owner:$f" >"$src/$f";;
    esac
  done < <(git -C "$checkout" ls-tree -z --name-only "$owner")
  git -C "$checkout" show "$oldpeer:zeros3.go" >"$tmp/older/pre-src/zeros3.go"
else
  cp -- "$pinned/go.mod" "$src/go.mod"
  for f in "$pinned"/*.go;do [[ ${f##*/} == zeros3.go ]] || cp -L -- "$f" "$src/${f##*/}";done
  cp -- "$pre_source" "$tmp/older/pre-src/zeros3.go"
fi
hash "$src/zeros3_test.go" e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
hash "$tmp/older/pre-src/zeros3.go" 26d4845f8fcf95fcc08a7be1edf800038a39836a
copy_audit() {
  for f in "$@";do cp -- "$audit_root/$f" "$src/${f##*/}";done
}
copy_audit ma2668/{arm_labels_test.go,arm_raw_test.go,arm_stock_test.go,bundle_buffers_test.go} \
  ma2672/stock_catalog_test.go ma2676/catalog_holdout_test.go ma2679/{proof_buffers_test.go,stock_proof_test.go} \
  ma2680/{branch_reply_test.go,old_reply_test.go} ma2681/dense_process_test.go
tests='TestDF45ProducerIdentity|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ImportProofsRepairAndFailClosed|TestDF90ExportCanonicalAcrossStoreHistories|TestMA2668ExactBundleRecordsAcrossReaderVariants|TestMA2676ChurnedCatalogProofSurvivesConcurrentFreshReads|TestMA2679BundleProofCopiesStayExactOnHealthyReuse|TestMA2680SizedBranchReplyMatchesAppend|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer|TestFB16SignedProjectionReplication'
case "$mode" in
 bundle)
  copy_audit ma2683/{manifest_pass_test.go,stock_manifest_test.go} ma2685/wide_manifest_test.go \
    ma2687/{store_manifest_test.go,stock_store_manifest_test.go} ma2690/{delta_classification_test.go,stock_delta_export_test.go}
  tests+="|TestMA2683OneManifestPassPreservesDescriptors|TestMA2685WideManifestProjectionKeepsExactOrder|TestMA2687StoredManifestVerificationExact|TestMA2690DeltaExportExact"
  if grep -q '^+func (s \*Store) readStoredBundleRows' "$audit_root/ma2700/replay-addon-manifests-and-delta.patch";then
    copy_audit ma2693/{export_inventory_test.go,export_inventory_stock_test.go}
    tests+="|TestMA2693ExactSnapshotExportPlanningAndWire"
  fi;;
 cold|projection)
  copy_audit ma2689/cold_variants_test.go ma2695/{stock_build_projection_test.go,cold_native_test.go}
  tests+="|TestMA2689ProjectionColdBuildExact|TestFB16ProjectionRandomized"
  if [[ "$mode" == projection ]];then
    copy_audit ma2696/{old_hint_positions_test.go,hint_positions_test.go}
    tests+="|TestMA2696HintMultisetsAndOrderingExact"
  fi;;
esac
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOFLAGS='-p=1 -buildvcs=false'
[[ "$(go env GOHOSTOS)" == linux && "$(go env GOHOSTARCH)" == amd64 ]] || {
  printf 'Full qualification needs Linux amd64 (source-only can run anywhere with Bash, Git and patch).\n' >&2;exit 4;
}
export GOOS=linux GOARCH=amd64
# Compatibility executables are ordinary Go builds from checked sources.
CGO_ENABLED=0 go build -o "$tmp/older/dense" "$tmp/older/dense-src/zeros3.go"
CGO_ENABLED=0 go build -o "$tmp/older/pre" "$tmp/older/pre-src/zeros3.go"
export MA2681_DENSE="$tmp/older/dense" ZEROS3_TEST_PRE_FB16="$tmp/older/pre"
export MA2668_SOURCE="$first" MA2679_SOURCE="$first" MA2683_SOURCE="$first"
export MA2668_CMAKE="$fixtures/cmake-4.3.6.tar.gz" MA2679_CMAKE="$fixtures/cmake-4.3.6.tar.gz"
export MA2680_CMAKE="$fixtures/cmake-4.3.6.tar.gz" MA2689_CMAKE="$fixtures/cmake-4.3.6.tar.gz" MA2696_CMAKE="$fixtures/cmake-4.3.6.tar.gz"
export MA2683_CURL="$fixtures/curl-8.24.0.tar.gz" MA2687_CURL="$fixtures/curl-8.24.0.tar.gz" MA2690_CURL="$fixtures/curl-8.24.0.tar.gz"
export MA2575_ARM=fixed
cd "$src"
go test -short -v -run "^($tests)\$" -count=1 -timeout=6m | tee "$tmp/focus.log"
IFS='|' read -r -a required <<<"$tests"
for name in "${required[@]}";do
  grep -q "^--- PASS: $name " "$tmp/focus.log" || { printf 'Required test did not pass: %s\n' "$name" >&2; exit 5; }
done
if [[ ${QUALIFY_FOCUS_ONLY:-0} == 1 ]];then
  printf 'Focused tests passed for %s; race and cross-builds were not requested.\n' "$mode"
  exit 0
fi
CGO_ENABLED=1 go test -race -short -v -run "^($tests)\$" -count=1 -timeout=6m | tee "$tmp/race.log"
for name in "${required[@]}";do
  grep -q "^--- PASS: $name " "$tmp/race.log" || { printf 'Required race test did not pass: %s\n' "$name" >&2; exit 5; }
done
for arch in amd64 arm64;do
  CGO_ENABLED=0 GOARCH="$arch" go build -o "$tmp/zeros3-linux-$arch" zeros3.go
done
printf 'Qualified %s (Linux amd64/arm64)\n' "$mode"
