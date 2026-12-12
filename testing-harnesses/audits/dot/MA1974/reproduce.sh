#!/usr/bin/env bash
set -euo pipefail
[[ $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK {1974|1977}" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; mode="$4"
case "$mode" in 1974|1977) ;; *) exit 2 ;; esac
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/tmp"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
cd "$work"; git -C "$repo" show 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1:zeros3.go >zeros3.go
test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
for n in 1973 1974;do read_audit "MA$n/generate.py" >add.py; python3 add.py zeros3.go;done
read_audit "MA$mode/ma${mode}_test.go" >experiment_test.go
gofmt -w zeros3.go experiment_test.go
tar --sort=name --mtime=@18000 --owner=0 --group=0 --numeric-owner -cf ssa.tar -C "$(go env GOROOT)/src/cmd/compile/internal" ssa
printf '%s  %s\n' 78d996941eadb82d401806c5692cc4849f287c6d7ef2250dca6afd94ed43bef9 ssa.tar | sha256sum -c -
export MA1974_CORPUS="$work/ssa.tar" MA1977_CORPUS="$work/ssa.tar"
go test -short -v -count=1 -run "^TestMA$mode" -timeout=150s zeros3.go experiment_test.go
