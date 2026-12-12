#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"
[[ ! -e "$work" ]] || exit 2
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/tmp" "$work/corpus"; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
cd "$work"; git -C "$repo" show 22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1:zeros3.go >zeros3.go
test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
read_audit LR620/lr620_test.go >lr620_test.go
read_audit LR622/lr622_test.go >lr622_test.go
read_audit LR620/source-sha256.txt >source-sha256.txt
read_audit LR621/zstd-source-sha256.txt >>source-sha256.txt
(
 cd corpus
 for v in 1.24.0 1.26.3 1.28.0 1.28.3; do curl -fsS --proto '=https' --max-time 35 "https://nginx.org/download/nginx-$v.tar.gz" -o "nginx-$v.tar.gz"; done
 for v in 8.14.1 8.15.0 8.16.0 8.17.0; do curl -fsS --proto '=https' --max-time 35 "https://curl.se/download/curl-$v.tar.gz" -o "curl-$v.tar.gz"; done
 for v in 1.5.4 1.5.5 1.5.6 1.5.7; do curl -fsSL --proto '=https' --max-time 35 "https://codeload.github.com/meta/zstd/tar.gz/refs/tags/v$v" -o "zstd-$v.tar.gz"; done
 sha256sum -c ../source-sha256.txt
)
LR622_CORPUS="$work/corpus" go test -short -v -count=1 -run '^TestLR622FirstTrialRetentionProxy$' -timeout=240s zeros3.go lr620_test.go lr622_test.go
