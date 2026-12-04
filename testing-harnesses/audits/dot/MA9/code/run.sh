#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; mode=${4:-test}
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw" "$scratch/bin"
for v in base opengc buffer borrow compare keys; do
 w="$scratch/ma9-$v"
 git -C "$repo" worktree add --quiet --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v != base ]]; then
   p="$here/../patches/$v.patch"
   if [[ $mode == prepare ]]; then
    python3 "$here/variants.py" "$v"
    "$(dirname "$go")/gofmt" -w zeros3.go
    git diff -- zeros3.go > "$p"
   else
    git apply --check "$p"; git apply "$p"
   fi
  fi
  sha256sum zeros3.go
  if [[ $mode != prepare ]]; then
   cp "$here/ma9_test.go" "$here/ma9_opengc_test.go" .
   "$go" test -c -o "$scratch/bin/ma9-$v.test"
   case "$v" in
    base|opengc)
     code=0
     "$scratch/bin/ma9-$v.test" -test.v -test.run '^TestMA9OverlappingOpensRestoreGOGC$' > "$scratch/raw/gc-$v.log" 2>&1 || code=$?
     if [[ $v == opengc ]]; then
      [[ $code -eq 0 ]] || exit 1; grep -q '^PASS$' "$scratch/raw/gc-$v.log"
     else
      [[ $code -eq 1 ]] || exit 1; grep -q 'got 400/123/400' "$scratch/raw/gc-$v.log"
     fi
    ;;
   esac
   "$scratch/bin/ma9-$v.test" -test.v -test.run '^(TestMA9ReplayModes|TestMA9NativePageLookup|TestJournal_MultiFrameReplay|TestFB01CleanJournalReopensUnchanged|TestFB01RWatermarkLifecycle|TestP3_JournalApplyErrorYieldsToJournalError|TestNSPageRejectsMalformedStructure|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestOrdinaryOpenUsesNamespaceCheckpoint)$'
  fi
 ) > "$scratch/raw/qual-$v.log" 2>&1
done
if [[ $mode == prepare ]]; then exit; fi
for var in buffer borrow compare keys; do
 case "$var" in
 buffer|borrow) regex='^BenchmarkMA9(Replay|SharedOpen)$';;
 compare|keys) regex='^BenchmarkMA9Page$';;
 esac
 for pair in {1..5}; do
  order=(base "$var")
  if (( pair%2==0 )); then order=("$var" base); fi
  for v in "${order[@]}"; do
   printf 'lane=%s pair=%s version=%s\n' "$var" "$pair" "$v"
   "$scratch/bin/ma9-$v.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=120ms
  done
 done > "$scratch/raw/$var.txt"
done
