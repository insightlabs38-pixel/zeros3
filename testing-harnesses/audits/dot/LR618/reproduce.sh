#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {1940|1941|1942|1944}" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"
case "$mode" in 1940|1941|1942|1944) ;; *) exit 2 ;; esac
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/tmp"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
transform(){ read_audit "$1/generate.py" >transform.py; shift; python3 transform.py zeros3.go "$@"; }
cd "$work"
git -C "$repo" show 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1:zeros3.go >zeros3.go
test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
cp zeros3.go baseline.go
transform MA1937 baseline.go
gofmt -w zeros3.go
if [[ "$mode" == 1940 || "$mode" == 1944 ]];then transform MA1938; gofmt -w zeros3.go; transform MA1940; fi
if [[ "$mode" == 1944 ]];then gofmt -w zeros3.go; transform MA1944; fi
if [[ "$mode" == 1941 ]];then transform MA1941; fi
read_audit "MA$mode/ma${mode}_test.go" >experiment_test.go
gofmt -w zeros3.go experiment_test.go
goroot="$(go env GOROOT)/src"
make_tar(){ tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf "$1.tar" -C "$2" "${@:3}"; }
make_tar ssa "$goroot/cmd/compile/internal" ssa
make_tar net-http "$goroot/net" http
make_tar stdlib-extra "$goroot" archive compress encoding
sha256sum -c <<'CHECK'
78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9  ssa.tar
42eecdc9e366f7445d9c424d6ee785a50f10d87b702264da1239b253fa7bf355  net-http.tar
4b522e40fa52f5a0dc5533e844a7dc0b4916bf63c512e1024ae6b55e96b0e1dc  stdlib-extra.tar
CHECK
export MA1940_CORPORA="$work/ssa.tar:$work/net-http.tar:$work/stdlib-extra.tar"
export MA1944_CORPORA="$MA1940_CORPORA"
export MA1942_CORPORA="$MA1940_CORPORA" MA1941_CORPUS="$work/ssa.tar"
go test -short -v -count=1 -run "^TestMA$mode" -timeout=150s zeros3.go experiment_test.go
