#!/usr/bin/env bash
set -euo pipefail
d=$1; p="$d/post-df124"; q="$p/region-shortlist-screen"
for retry in 1 2 3 4 5; do test ! -s "$q/stage.exit" || break; sleep 1; done
test "$(cat "$q/stage.exit")" = 0
test "$(date +%s)" -lt "$(date -u -d '2026-12-18 17:53 UTC' +%s)"
read -r ref base <"$q/base.txt"
test "$(git hash-object "$ref/zeros3.go")" = "$base"
export AUDIT_REGION_NATIVE_SOURCE="$ref"
w=$(cat "$q/worktree")
export GOMAXPROCS=2 GOCACHE=/tmp/zs-prune-history-cache GOFLAGS="-p=1 -buildvcs=false" GOTMPDIR="$p/history-point-screen/compile-tmp" TMPDIR="$p/history-point-screen/fixture-tmp" PATH="$d/toolchain/go/bin:$PATH"
for arm in stock exactcap heap; do
 dest="$w/$arm"
 cp "$q/real-probe.go.txt" "$dest/audit_rank_real_test.go"
 (cd "$dest"; go test -c -o "$q/bin/$arm-real") >"$q/$arm-real.build.log" 2>&1
 (cd "$dest"; "$q/bin/$arm-real" -test.run='^TestAuditRegionRealExact$' -test.v) >"$q/$arm-real.proof.log" 2>&1
 grep -Eo 'RANK-(CORPUS|REAL)=[0-9a-f]{64}' "$q/$arm-real.proof.log" >"$q/$arm-real.sha"
 cmp "$q/stock-real.sha" "$q/$arm-real.sha"
done
for r in 1 2 3 4 5 6; do
 if ((r % 2)); then arms=(stock exactcap heap stock); else arms=(stock heap exactcap stock); fi
 for arm in "${arms[@]}"; do
  test "$(date +%s)" -lt "$(date -u -d '2026-12-18 17:56 UTC' +%s)"
  echo "round=$r arm=$arm"
  (cd "$w/$arm"; "$q/bin/$arm-real" -test.run='^$' -test.bench='^BenchmarkAuditRegionReal$' -test.benchtime=200ms -test.benchmem)
 done
done >"$q/real.measure.log" 2>&1
