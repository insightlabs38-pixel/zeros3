#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3407/run.exit || exit 0
test "$(cat ma3382/run.exit)" = 0
. ./run-tools/run_phase.sh
mkdir -p ma3407/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3407/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3407/src/;done
cp ma3382/upstream/zeros3.go ma3407/src/zeros3.go
cp ma3407/ma3407_test.go ma3407/src/audit_prefetch_scratch_test.go
cd ma3407/src
gofmt -w audit_prefetch_scratch_test.go
test "$(git hash-object zeros3.go)" = 379e2843c58b26c3a97af3799f458a923bb302ab
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3382/owner-root.json zeros3.go audit_prefetch_scratch_test.go);$GOMAXPROCS"
# A text receipt alone cannot replace an unexported CPU profile mid-stage:
# generate again only if the profile is missing and its top tables aren't complete.
if [[ ! -f ../raw/0-dense-flat.txt || ! -f ../raw/1-sparse-flat.txt || ! -f ../raw/2-sparse-flat.txt || ! -f ../raw/3-dense-flat.txt ]];then
  if [[ ! -f ../tmp/0-dense.pprof || ! -f ../tmp/1-sparse.pprof || ! -f ../tmp/2-sparse.pprof || ! -f ../tmp/3-dense.pprof ]];then
    rm -f ../raw/profile.log ../raw/profile.log.profile.sha256
  fi
  run_phase profile ../raw/profile.log env MA3407_PROFILES="$r/ma3407/tmp" go test -v -run '^TestMA3407MatchedLayoutReplay$' -count=1 -timeout=230s
  test "$(grep -c 'MA3407 exact' ../raw/profile.log)" = 4
  for lane in 0-dense 1-sparse 2-sparse 3-dense;do
    for kind in flat cum;do
      flags=(-top -nodecount=25)
      if [[ "$kind" = cum ]];then flags+=(-cum);fi
      go tool pprof "${flags[@]}" "../tmp/$lane.pprof" | sed 's|/workspace/[^ ]*|[workspace]|g' >"../raw/$lane-$kind.txt"
      grep -q 'Showing nodes' "../raw/$lane-$kind.txt"
    done
  done
fi
printf '0\n' >../run.exit
