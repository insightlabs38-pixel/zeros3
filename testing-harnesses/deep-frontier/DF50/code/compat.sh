#!/bin/sh
# DF50 compatibility: the DF49 binary and the DF50 binary alternate on one store (plan cache written by each,
# bodies published by DF50's optimize -apply), each verifying -deep after the other. usage: compat.sh SCRATCH OUT
set -e
S=$(realpath -m "$1"); O=$(realpath -m "$2"); R=$(pwd); mkdir -p "$S" "$O"
rm -rf "$S/df49"; git worktree add -q --detach "$S/df49" a43758fb
(cd "$S/df49" && CGO_ENABLED=0 go build -trimpath -o "$S/z49" zeros3.go)
git worktree remove --force "$S/df49"
CGO_ENABLED=0 go build -trimpath -o "$S/z50" zeros3.go
cp testing-harnesses/deep-frontier/DF50/code/zeros3_df50pop_test.go.txt zeros3_df50pop_test.go
trap 'rm -f "$R/zeros3_df50pop_test.go"' EXIT
rm -rf "$S/store"; DF50_STORE="$S/store" DF50_SEED=9900 go test -tags df50pop -run '^TestDF50Populate$' -count=1 . >/dev/null
step() { n=$1; shift; "$@" > "$O/$n.json" 2> "$O/$n.err"; echo "$n exit $?" >> "$O/steps.txt"; }
: > "$O/steps.txt"
step 1-z50-optimize-apply "$S/z50" authority optimize -store "$S/store" -apply
step 2-z49-verify "$S/z49" verify -deep -json -store "$S/store"
step 3-z49-optimize "$S/z49" authority optimize -store "$S/store"
step 4-z50-verify "$S/z50" verify -deep -json -store "$S/store"
step 5-z50-optimize "$S/z50" authority optimize -store "$S/store"
step 6-z49-optimize-apply "$S/z49" authority optimize -store "$S/store" -apply
step 7-z50-verify "$S/z50" verify -deep -json -store "$S/store"
step 8-z49-verify "$S/z49" verify -deep -json -store "$S/store"
python3 -I - "$O" <<'PY' | tee "$O/summary.txt"
import json, sys, glob, os
o = sys.argv[1]
print(open(f"{o}/steps.txt").read().strip())
for p in sorted(glob.glob(f"{o}/*.json")):
    try: r = json.load(open(p))
    except Exception as e: print(os.path.basename(p), "unparsable", e); continue
    u = r.get("reuse") or {}
    print(os.path.basename(p), "ok" if r.get("ok", r.get("OK", True)) else "NOT OK", "issues", len(r.get("issues") or r.get("Issues") or []),
          "P hits/misses", u.get("option_hits"), u.get("option_misses"), "applied", r.get("applied"))
PY
sha256sum "$S/z49" "$S/z50" | sed "s|$S/||" >> "$O/summary.txt"
