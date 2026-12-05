#!/usr/bin/env bash
set -euo pipefail
repo=$1;parent=$2;stage=$3;at=$4;upstream=$5
grep -q '^PASS$' raw/capture-p1.txt
grep -q '^PASS$' raw/capture-p4.txt
grep -q '200 brute-force' raw/model-selftest.txt
for q in qualified-tests qualified-race qualified-vet compact-interleaved-exact compact-split-exact probe-exact;do grep -q '^PASS$' "raw/$q.txt";done
test "$(wc -l <raw/standalone.sha256)" = 2
grep -q '^interleaved no$' raw/qualification-selection.txt
grep -q 'LR38CONCURRENT workers=8' raw/qualified-race.txt
python3 code/table_results.py 3 4
python3 code/follow_summary.py schedule
python3 code/follow_summary.py
python3 code/model_summary.py >raw/model-summary.tsv
python3 code/report.py
out="$stage/LR38";mkdir -p "$out"/{code,raw,patches}
cp README.md METHOD.md REPRODUCE.md SOURCES.md PLAN.md NEXT.md "$out/"
cp code/*.{py,sh,go} "$out/code/"
cp patches/*.patch "$out/patches/"
cp raw/{source.sha256,refs-claim.txt,refs-close.txt,environment.txt,fulltext.tsv,model-summary.tsv,model-results.tsv,phase-summary.tsv,model-selftest.txt,trace-sha256.tsv,trace-build.sha256,compact-build.sha256,traces-p?-?.tar.xz,dense-phases.tsv,*-pairs.tsv,compact-projection.tsv,qualification-selection.txt,standalone.sha256,verdict.txt,admissions.tsv} "$out/raw/"
normalize(){ sed -E "s|$PWD/tmp|<scratch>|g;s|$PWD|<unit>|g"; }
for f in raw/{capture-p1.txt,capture-p4.txt,dense-prepare.txt,hetero-prepare.txt,dense-trace.txt,compact-interleaved-exact.txt,compact-split-exact.txt,probe-exact.txt,qualified-tests.txt,qualified-race.txt,qualified-vet.txt};do
    normalize <"$f" >"$out/raw/$(basename "$f")"
done
for k in screen native schedule direct probe;do
    for f in raw/"$k"-*.{txt,rss};do
        if [ -f "$f" ] && [[ "$f" =~ (-[0-9]+[.]txt|-[-0-9]+[.]rss)$ ]]; then
            printf '\n=== %s ===\n' "$(basename "$f")";normalize <"$f"
        fi
    done >"$out/raw/$k-timing.log"
done
python3 code/ledgers.py "$stage" "$repo" "$parent"
printf '# ZeroS3 Dot research state\n\n- LR38 closed PROMISING for the exact memory-oriented slot prototype, %s. No stock default replacement, table width or window size changes recommended. Default 48 MiB LRU held; the verification timing window reverses direction under mixed sizes. See LR38/README.md.\n- Pin DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. Latest observed upstream %s.\n- Next: MA60 starting DF39 line 92,273 at repOpts; shift only if newer explicitly closed development source is available. See LR38/NEXT.md. No active lease claimed.\n' "$at" "$upstream" >"$stage/STATE.md"
