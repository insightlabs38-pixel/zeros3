#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 || $# == 4 ]] || { echo "usage: $0 REPO AUDIT_REF FRESH_WORK [--prepare-only]" >&2; exit 2; }
repo="$(realpath "$1")"; ref="$2"; work="$(realpath -m "$3")"; action="${4:-run}"
[[ "$action" == run || "$action" == --prepare-only ]] || exit 2
[[ ! -e "$work" ]] || exit 2
base=22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
[[ "$(go version)" == 'go version go1.27.0 linux/'* ]] || exit 2
mkdir -p "$work/"{baseline,candidate,tmp}
export GOTMPDIR="$work/tmp"
read_audit(){ git -C "$repo" show "$ref:testing-harnesses/audits/dot/$1"; }
mapfile -t files < <(git -C "$repo" ls-tree --name-only "$base" | grep -E '^(go\.mod|go\.sum|[^/]+\.go)$')
git -C "$repo" archive "$base" -- "${files[@]}" | tar -x -C "$work/baseline"
test "$(git hash-object "$work/baseline/zeros3.go")" = 5823528b8c2670ef6a7b602fae92f91b3bad5fd9
read_audit MA1952/ma1952_cross_test.go >"$work/baseline/ma1952_cross_test.go"
cp -a "$work/baseline/." "$work/candidate/"
cd "$work/candidate"
read_audit MA1952/df79-exact-streamed-shortlist-key.patch | patch --batch --fuzz=0 -p1
read_audit MA1952/ma1952_key_test.go >ma1952_key_test.go
printf 'Prepared cache-key engine blob %s\n' "$(git hash-object zeros3.go)"
[[ "$action" != --prepare-only ]] || exit 0
go test -short -v -run '^TestMA1952ShortlistKeyStreaming$' -count=1 -timeout=150s .
(cd "$work/baseline"; go test -c -o "$work/old.test" .)
go test -c -o "$work/new.test" .
export MA1952_ROOT="$work/cache-fixture"
mkdir "$MA1952_ROOT"
MA1952_ROLE=seed "$work/old.test" -test.v -test.run '^TestMA1952CrossExecutableCache$' -test.timeout 150s
for MA1952_ROLE in upgrade warm; do
 export MA1952_ROLE
 "$work/new.test" -test.v -test.run '^TestMA1952CrossExecutableCache$' -test.timeout 150s
done
