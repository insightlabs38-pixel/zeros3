#!/bin/bash
set -euo pipefail
repo=${1:?repo};parent=${2:?parent};stage=${3:?stage};at=${4:?time};upstream=${5:?upstream}
for m in prealloc scale;do cmp raw/native-stock.receipt "raw/native-$m.receipt";done
grep -q '^PASS$' raw/native-scale.txt
test "$(grep -c '^PASS$' raw/qualify-prealloc.txt)" -ge 2
test "$(grep -c 'LR37LEGACY ' raw/native-scale.txt)" = 2
test "$(grep -c 'LR37ENVELOPE ' raw/native-scale.txt)" = 4
test "$(find captures -type f -name '*.rgpc' |wc -l)" = 11
sha256sum -c raw/freeze.sha256
out="$stage/LR37"
mkdir -p "$out"/{code,raw,patches,captures}
cp README.md SOURCES.md PLAN.md FROZEN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp -a captures/{train,holdout} "$out/captures/"
cp raw/{source.sha256,refs-claim.txt,overlap.txt,refs-close.txt,paper-fingerprints.tsv,public-sources.tsv,freeze.sha256,captures-small.tsv,captures-wide.tsv,diagnosis.tsv,order-control.txt,close-load-note.txt,*-summary.tsv,*-final-screen.txt,native-*.receipt,native-patch-*.sha256,native-identity-control.txt} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD/full|<source>|g;s|$PWD|<unit>|g"; }
for f in raw/{capture.txt,capture-wide.txt,native-prepare.txt,native-stock.txt,native-prealloc.txt,native-scale.txt,native-standalone-*.txt,qualify-prealloc.txt};do
 normalize <"$f" >"$out/raw/${f##*/}"
done
for a in train holdout controls load;do
 for f in raw/"$a"-*-*.txt;do
  if [[ "$f" =~ -[0-9]+.txt$ ]];then printf '\n=== %s ===\n' "${f##*/}"; normalize <"$f";fi
 done >"$out/raw/$a-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- LR37 closed NEGATIVE_WITH_EVIDENCE on the general cache-compression gate, %s. One of three wide native holdouts saved a 4 KiB block. Keep exact scale code as an experiment; separately retain same-format loader patch.\n- %s\n- Pin DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. Latest upstream observed %s. Next MA57: candidate sets, reference accounting and evaluator/placement hot paths from line 89564 or its equivalent on the newest closed pin. No lease claimed.\n' "$at" "$(cat raw/close-load-note.txt)" "$upstream" >"$stage/STATE.md"
