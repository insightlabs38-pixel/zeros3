#!/usr/bin/env bash
set -euo pipefail
d=$1; p="$d/post-df124";q="$p/retire-batch-screen";ref=/tmp/zs-history-ordered-carry
scratch="$p/history-point-screen/compile-tmp";G="$d/toolchain/go/bin/go"
test "$(date +%s)" -lt "$(date -u -d '2026-12-18 18:00 UTC' +%s)"
test "$(git hash-object "$ref/zeros3.go")" = 58973d46b8e24ebc32c947cd6160308c588d737f
export GOMAXPROCS=2 GOCACHE=/tmp/zs-prune-history-cache GOTMPDIR="$scratch"
export TMPDIR="$p/history-point-screen/fixture-tmp" AUDIT_ORDERED_HISTORY_FIXTURE="$p/history-point-screen/prune-carryforward/fixture" GOFLAGS="-p=1 -buildvcs=false"
export PATH="$d/toolchain/go/bin:$PATH"
for arm in stock 32 128; do
 root="/tmp/zs-retire-batch-$arm";mkdir -p "$root"
 cp -al "$ref"/go.mod "$ref"/zeros3*_test.go "$root/"
 cp "$ref/zeros3.go" "$root/zeros3.go"
 if [[ "$arm" != stock ]]; then python3 "$q/batch-arm.py" "$root/zeros3.go" "$arm"; fi
 "$d/toolchain/go/bin/gofmt" -w "$root/zeros3.go"
 for n in concurrent-reader-probe durable-probe clone-helper;do cp "$q/$n.go.txt" "$root/audit_retire_${n//-/_}_test.go";done
 (cd "$root"; "$G" test -c -o retire.test .) >"$q/$arm.build.log" 2>&1
 (cd "$root"; ./retire.test -test.run='^(TestDF50PrecisePurgeOnPrune|TestDF48MemoForgetsPrunedVersions|TestConsolidationStreamPruneErrorAfterCommit|TestPrune_SharedAndRestoredRootsStayPinned)$' -test.v) >"$q/$arm.proof.log" 2>&1
done
for round in 1 2 3 4 5 6 7 8 9; do
 case $((round%3)) in
 1) arms="stock 32 128";;
 2) arms="128 stock 32";;
 0) arms="32 128 stock";;
 esac
 for arm in $arms; do
  root="/tmp/zs-retire-batch-$arm"
  (cd "$root"; ./retire.test -test.run='^TestAudit(StreamPruneDurable|RetireBatchWithReaders)$' -test.v) >"$q/$round-$arm.log" 2>&1
  grep 'STREAM case=' "$q/$round-$arm.log" | sed -E 's/^.*(STREAM case=.*) alloc=.*/\1/' >"$q/$round-$arm.hash"
  test "$(wc -l < "$q/$round-$arm.hash")" = 2
  cmp "$q/1-stock.hash" "$q/$round-$arm.hash"
 done
done
