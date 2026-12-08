#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
mkdir -p ma683/stores
export GOMAXPROCS=2
test "$(cat ma681/run.exit)" = 0
df -T ma683/stores >ma683/filesystem.txt
for family in typebox vuecore;do
 for arm in stock pool;do
  own="$(mktemp -d "$r/ma683/stores/$family.$arm.XXXXXX")"
  db="$own/data"
  (cd ma681/source;MA681_MANIFEST="$r/lr337/corpus/$family/manifest.tsv" MA681_STORE="$db" ../seed.test -test.v -test.run '^TestMA681SeedOwnedUpgradeStore$' -test.count=1)>"ma683/$family.$arm.seed.log" 2>&1
  if test "$arm" = stock;then bin="$r/ma681/stock";else bin="$r/ma679/zeros3";fi
  args=(authority optimize -store "$db" -profile archive -order oldest -max-bases 3 -max-depth 4 -candidates 8 -min-saving 0.02)
  "$bin" "${args[@]}" >"ma683/$family.$arm.first.json" 2>"ma683/$family.$arm.first.log"
  strace -f -qq -yy -s 200 -e trace=openat,close,read,pread64,utimensat,newfstatat -o "ma683/$family.$arm.trace" "$bin" "${args[@]}" >"ma683/$family.$arm.warm.json" 2>"ma683/$family.$arm.warm.log"
  case "$own" in "$r"/ma683/stores/"$family.$arm."*) rm -r -- "$own";;*) exit 5;;esac
 done
done
python3 ma683/reduce.py ma683 >ma683/counts.tsv
