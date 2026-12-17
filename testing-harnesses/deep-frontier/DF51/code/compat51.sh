#!/bin/sh
# DF51 compatibility: cold stores written by DF50 and DF51 are rewritten (repack -recompress, which re-selects
# dictionaries and re-codes every cold record) by the other binary, and both binaries verify -deep every state.
# usage: compat51.sh SCRATCH OUT FAMILYDIR   (SCRATCH holds labbase.test, labcand.test and the base worktree)
set -e
S=$(realpath -m "$1"); O=$(realpath -m "$2"); F=$(realpath -m "$3"); mkdir -p "$O"
(cd "$S/base" && CGO_ENABLED=0 go build -trimpath -o "$S/z50" zeros3.go)
CGO_ENABLED=0 go build -trimpath -o "$S/z51" zeros3.go
rm -rf "$S/cst50" "$S/cst51"
DF51_KEEP="$S/cst50" DF51_COLD="$F" "$S/labbase.test" -test.run 'TestDF51ColdLab$' > "$O/0-lab-base.txt" 2>&1
DF51_KEEP="$S/cst51" DF51_COLD="$F" "$S/labcand.test" -test.run 'TestDF51ColdLab$' > "$O/0-lab-cand.txt" 2>&1
step() { n=$1; shift; set +e; "$@" > "$O/$n.json" 2> "$O/$n.err"; echo "$n exit $?" >> "$O/steps.txt"; set -e; }
: > "$O/steps.txt"
step 1-z50-verify-cst51 "$S/z50" verify -deep -json -store "$S/cst51"
step 2-z51-verify-cst50 "$S/z51" verify -deep -json -store "$S/cst50"
step 3-z51-recompress-cst50 "$S/z51" repack -store "$S/cst50" -apply -recompress -max-live-percent 100 -json
step 4-z50-verify-cst50 "$S/z50" verify -deep -json -store "$S/cst50"
step 5-z51-verify-cst50 "$S/z51" verify -deep -json -store "$S/cst50"
step 6-z50-recompress-cst51 "$S/z50" repack -store "$S/cst51" -apply -recompress -max-live-percent 100 -json
step 7-z51-verify-cst51 "$S/z51" verify -deep -json -store "$S/cst51"
step 8-z50-verify-cst51 "$S/z50" verify -deep -json -store "$S/cst51"
python3 -I - "$O" <<'PY' | tee "$O/summary.txt"
import json, sys, glob, os
o = sys.argv[1]
print(open(f"{o}/steps.txt").read().strip())
for p in sorted(glob.glob(f"{o}/*.json")):
    try: r = json.load(open(p))
    except Exception as e: print(os.path.basename(p), "unparsable", e); continue
    print(os.path.basename(p), "ok" if r.get("ok", r.get("OK", True)) else "NOT OK", "issues", len(r.get("issues") or r.get("Issues") or []),
          "packs_checked", r.get("packs_checked"), "chunks_checked", r.get("chunks_checked"), "rewritten", r.get("packs_rewritten", r.get("PacksRewritten")))
PY
grep -h DF51COLD "$O"/0-lab-*.txt | cut -f1-8 >> "$O/summary.txt"
sha256sum "$S/z50" "$S/z51" | sed "s|$S/||" >> "$O/summary.txt"
