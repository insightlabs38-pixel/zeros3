#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4376/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2100000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4376/src
tmp="$(mktemp -d /tmp/zs-sqlite-view.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
python3 ma4372/generate.py owner-df117118/upstream/zeros3.go ma4376/src/zeros3.go ma4366/generate.py
python3 ma4376/replay.py ma4372/check.go ma4376/src/view_test.go
# Use the existing source adapter helpers, without the unused old test entry.
{ echo 'package main'; echo 'import "io"'; sed -n '/^type sqlite4364Src /,/^type sqlite4364Pref /p' ma4364/check.go | head -n -1; } >ma4376/src/adapter_test.go
cd ma4376/src;gofmt -w zeros3.go view_test.go adapter_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go view_test.go adapter_test.go)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -run '^TestSQLite4376CPU$' -v zeros3.go view_test.go adapter_test.go
done
printf '0\n' >../run.exit
