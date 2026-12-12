#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work"/{stock,candidate,tmp,bin}; export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
read_audit MA2004/instrument.py > "$work/instrument.py"
for mode in stock candidate; do
 git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/$mode"
 cd "$work/$mode"
 test "$(git hash-object zeros3.go)" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
 if [[ "$mode" == candidate ]]; then
  read_audit MA1998/df79-constant-time-remote-index-recency.patch | patch --batch --fuzz=0 -p1
  test "$(git hash-object zeros3.go)" = 911c52df81327e92926fdcce1ca0d1f22cc43008
 fi
 printf 'Prepared %s engine blob %s\n' "$mode" "$(git hash-object zeros3.go)"
 read_audit MA2004/ma2004_test.go > ma2004_test.go
 read_audit "MA2004/reset-$mode.go" > ma2004_reset_test.go
 python3 "$work/instrument.py" zeros3.go
 gofmt -w zeros3.go ma2004_test.go ma2004_reset_test.go
 if [[ "$action" == run ]]; then go test -c -o "$work/bin/$mode.test" .; fi
done
[[ "$action" == run ]] || exit 0
read_audit MA2004/replay.sh > "$work/replay.sh"
bash "$work/replay.sh" "$work/bin"
