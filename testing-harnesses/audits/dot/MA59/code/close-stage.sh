#!/usr/bin/env bash
set -euo pipefail
repo=$1;parent=$2;stage=$3;at=$4;upstream=$5
test "$(grep -c 'recovery divergence' raw/recovery-stock-expanded.txt)" = 4
test "$(grep -c 'MA59RECOVERY' raw/recovery-fixed-expanded.txt)" = 4
for p in composed-suite composed-native composed-race composed-vet; do
  grep -q '^PASS$' "raw/$p.txt"
done
grep -q 'MA59APPLY applied=20' raw/composed-suite.txt
test "$(wc -l <raw/standalone.sha256)" = 2
test "$(awk 'NR==2{print $1}' raw/patch-composed.sha256)" = "$(awk 'NR==1{print $1}' raw/standalone.sha256)"
python3 code/summarize.py 3
python3 code/report.py
for f in raw/{refine,writer-native,writer-direct,window}-pairs.tsv;do test -s "$f";done
out="$stage/MA59";mkdir -p "$out"/{code,patches,raw}
cp README.md PLAN.md METHOD.md REPRODUCE.md NEXT.md "$out/"
cp code/* "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{refs-claim.txt,refs-close.txt,environment.txt,upstream-overlap.txt,phase-source.sha256,source.sha256,scope.sha256,patch-composed.sha256,standalone.sha256,test-identities.sha256,admissions.tsv,*-pairs.tsv} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD|<unit>|g"; }
for f in raw/{recovery-stock-expanded.txt,recovery-fixed-expanded.txt,phases.txt,pprof-*.txt,window-prepare.txt,window-screen.txt,compiled-budget.txt,writer-*-exact.txt,composed-*.txt,refine-*-small.txt};do
  normalize <"$f" >"$out/raw/$(basename "$f")"
done
for k in refine writer window;do
  for f in raw/"$k"-*-[123].{txt,rss};do
    if [ -f "$f" ];then printf '\n=== %s ===\n' "$(basename "$f")"; normalize <"$f";fi
  done >"$out/raw/$k-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- MA59 closed EFFECTIVE, %s. Verified transient target recovery on parallel and sparse paths; complete warm sketch refinement reuse and exact cold metadata writer reuse. Retained existing window trimming, recorded opt-in compiled-budget behavior.\n- Reviewed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 91,193–92,272. Latest upstream observed %s.\n- Next: LR38 recent evidence on exact immutable single-index cache economics within the original byte budget. See MA59/NEXT.md. Next contiguous MA starts at DF39 line 92,273 or equivalent in newest explicitly closed source. No lease claimed.\n' "$at" "$upstream" >"$stage/STATE.md"
