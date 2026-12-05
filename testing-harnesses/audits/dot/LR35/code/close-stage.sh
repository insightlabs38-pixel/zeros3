#!/bin/bash
set -euo pipefail
repo=${1:?repo}; parent=${2:?parent}; stage=${3:?stage}; at=${4:?time}; dev=${5:?dev}
out="$stage/LR35"
for m in unroll period paged-period;do
 cmp raw/native-stock.receipt "raw/native-$m.receipt"
done
for q in qualify paged-qualify period-qualify paged-period-qualify;do
 grep -q '^PASS$' "raw/$q.txt"
 test "$(grep -c '^[0-9a-f]\{64\} ' "raw/$q.txt")" -ge 2
done
test "$(grep -c '^[0-9a-f]\{64\}' raw/period-patch-verify.txt)" = 2
mkdir -p "$out"/{code,raw,patches}
cp README.md PLAN.md METHOD.md REPRODUCE.md SOURCES.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/source.sha256 "$out/raw/"
cp raw/{fixtures.sha256,papers.sha256,patch-verify.txt,qualify.txt,*-qualify.txt,*summary.tsv,selection.tsv,period-prevalence.tsv,native-contender.txt} "$out/raw/"
cp raw/period-patch-verify.txt "$out/raw/"
for pat in exact- native-;do
 for f in raw/"$pat"*;do
  if [ -s "$f" ];then cp "$f" "$out/raw/";fi
 done
done
for pat in cycle recheck nativebench build;do
 for f in raw/"$pat"-*.txt;do
  if [ -s "$f" ];then printf "\n=== %s ===\n" "${f##*/}"; cat "$f"; fi
 done >"$out/raw/$pat-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
cat >"$stage/STATE.md" <<STATE
# ZeroS3 Dot research state

- LR35 closed PARTIAL, $at. Six full primary texts; exact 207 anchor and 288 periodic-boundary/preoccupied oracle cases, actual same-layout native two-base and 517-body grouped rebase receipts. Warm-up unroll does not materially improve the native workload. No default change.
- Separate narrow sparse+period guard: verified period-71 synthetic 512 KiB index build 5.48 ms → 0.071 ms and 16.78 MB → 0.320 MB allocated; physical cache backing 16.78 MB → 135168 B on the cache lane. Dense fallback overhead; no sampled authentic object/member has the required whole-source period. Repro code and independent patches preserved.
- Closed pin DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43; latest upstream observed $dev at LR35 close. Next MA53: AuthorityReadCost and virtual read accounting, continuing MA52; see LR35/NEXT.md. No lease claimed.
STATE
