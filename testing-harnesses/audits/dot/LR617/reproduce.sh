#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {1933|1934|1935}" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"
case "$mode" in 1933|1934|1935) ;; *) exit 2 ;; esac
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/tmp"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
cd "$work"
git -C "$repo" show 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1:zeros3.go >zeros3.go
test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
case "$mode" in
 1933|1934)
  tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf ssa.tar -C "$(go env GOROOT)/src/cmd/compile/internal" ssa
  printf '%s  %s\n' 78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9 ssa.tar | sha256sum -c -
  read_audit "MA$mode/generate.py" >runs.py
  python3 runs.py zeros3.go
  if [[ "$mode" == 1934 ]];then read_audit MA1934/add-compact.py >compact.py; python3 compact.py zeros3.go; fi
  read_audit "MA$mode/ma${mode}_test.go" >"ma${mode}_test.go"
  export MA1933_CORPUS="$work/ssa.tar" MA1934_CORPUS="$work/ssa.tar"
  ;;
 1935)
  read_audit MA1931/generate.py >scratch.py
  read_audit MA1934/add-compact.py >compact.py
  read_audit MA1935/generate.py >direct.py
  python3 scratch.py zeros3.go; python3 compact.py zeros3.go
  gofmt -w zeros3.go
  python3 direct.py zeros3.go
  read_audit MA1935/ma1935_test.go >ma1935_test.go
  ;;
esac
gofmt -w zeros3.go "ma${mode}_test.go"
go test -short -v -count=1 -run "^TestMA$mode" -timeout=150s zeros3.go "ma${mode}_test.go"
