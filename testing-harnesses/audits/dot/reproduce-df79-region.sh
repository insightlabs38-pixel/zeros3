#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 || $# == 5 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {workspace|postings|combined} [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"; action="${5:-run}"
case "$mode" in workspace|postings|combined) ;; *) exit 2 ;; esac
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
 workspace)
  read_audit MA1951/df79-private-region-feature-workspaces.patch | patch --batch --fuzz=0 -p1
  read_audit MA1951/ma1951_test.go >ma1951_test.go
  testname=MA1951BorrowedRegionWorkspaces
  ;;
 combined)
  read_audit MA1957/df79-combined-region-build-workspaces.patch | patch --batch --fuzz=0 -p1
  read_audit MA1950/ma1950_test.go >ma1950_test.go
  read_audit MA1951/ma1951_test.go >ma1951_test.go
  testname='MA1950DirectPostingScatterExact|MA1951BorrowedRegionWorkspaces|B7FeaturesBounded|B7UnionProgramsExact'
  ;;
 postings)
  read_audit MA1950/df79-exact-direct-region-posting-build.patch | patch --batch --fuzz=0 -p1
  read_audit MA1950/ma1950_test.go >ma1950_test.go
  testname=MA1950DirectPostingScatterExact
  ;;
esac
printf 'Prepared %s engine blob %s\n' "$mode" "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
go test -short -v -run "^Test($testname|B7(FeaturesDeterministic|IndexReference|ComplementaryRetrieval|OptimizeMultiBase|NegativeControls|DiscoveryDeterministic)|DF45ProducerIdentity)$" -count=1 -timeout=150s .
