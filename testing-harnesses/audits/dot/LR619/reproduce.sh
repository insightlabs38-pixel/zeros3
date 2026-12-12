#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {1947|1948|1949}" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"
case "$mode" in 1947|1948|1949) ;; *) exit 2 ;; esac
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/tmp"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
cd "$work"; git -C "$repo" show 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1:zeros3.go >zeros3.go
test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
read_audit "MA$mode/generate.py" >add.py; python3 add.py zeros3.go
read_audit "MA$mode/ma${mode}_test.go" >experiment_test.go
gofmt -w zeros3.go experiment_test.go
if [[ "$mode" != 1949 ]];then
 goroot="$(go env GOROOT)/src"
 tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf ssa.tar -C "$goroot/cmd/compile/internal" ssa
 tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf net-http.tar -C "$goroot/net" http
 sha256sum -c <<'CHECK'
78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9  ssa.tar
42eecdc9e366f7445d9c424d6ee785a50f10d87b702264da1239b253fa7bf355  net-http.tar
CHECK
 export MA1947_CORPORA="$work/ssa.tar:$work/net-http.tar"
 export MA1948_CORPORA="$MA1947_CORPORA"
fi
go test -short -v -count=1 -run "^TestMA$mode" -timeout=150s zeros3.go experiment_test.go
