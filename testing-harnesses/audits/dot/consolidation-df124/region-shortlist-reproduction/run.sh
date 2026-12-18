#!/usr/bin/env bash
set -euo pipefail
d=$1; ref=$2; expected=$3; p="$d/post-df124"; q="$p/region-shortlist-screen"
test "$(date +%s)" -lt "$(date -u -d '2026-12-18 17:53 UTC' +%s)"
test "$(git hash-object "$ref/zeros3.go")" = "$expected"
export GOMAXPROCS=2 GOCACHE=/tmp/zs-prune-history-cache GOFLAGS="-p=1 -buildvcs=false" GOTMPDIR="$p/history-point-screen/compile-tmp" TMPDIR="$p/history-point-screen/fixture-tmp"
export PATH="$d/toolchain/go/bin:$PATH"
w=$(mktemp -d /tmp/zs-region-shortlist.XXXXXX); echo "$w" >"$q/worktree"
mkdir -p "$q/bin"
if test "$(df -Pk /tmp | awk 'NR==2{print $4}')" -lt 650000; then go clean -cache; fi
for arm in stock exactcap heap; do
 dest="$w/$arm"; mkdir "$dest"
 cp -al "$ref/go.mod" "$dest/"
 cp "$q/probe.go.txt" "$dest/audit_rank_exact_test.go"
 cp "$ref/zeros3.go" "$dest/"
 if [[ $arm != stock ]]; then python3 "$q/arm.py" "$dest/zeros3.go" "$arm"; gofmt -w "$dest/zeros3.go"; fi
 # Low-cost path first: enough package to execute the actual region rank, not an emulation.
 (cd "$dest"; go test -c -o "$q/bin/$arm") >"$q/$arm.build.log" 2>&1
 (cd "$dest"; "$q/bin/$arm" -test.run='^TestAuditRegionRankExact$' -test.v) >"$q/$arm.proof.log" 2>&1
 grep -Eo 'RANK-EXACT=[0-9a-f]{64}' "$q/$arm.proof.log" >"$q/$arm.sha"
 cmp "$q/stock.sha" "$q/$arm.sha"
done
for r in 1 2 3 4 5 6; do
 if ((r % 2)); then arms=(stock exactcap heap stock); else arms=(stock heap exactcap stock); fi
 for arm in "${arms[@]}"; do
  test "$(date +%s)" -lt "$(date -u -d '2026-12-18 17:56 UTC' +%s)"
  echo "round=$r arm=$arm"
  (cd "$w/$arm"; "$q/bin/$arm" -test.run='^$' -test.bench='^BenchmarkAuditRegionRank$' -test.benchtime=100ms -test.benchmem)
 done
done >"$q/measure.log" 2>&1
