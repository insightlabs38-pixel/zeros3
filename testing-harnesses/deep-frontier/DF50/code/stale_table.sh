#!/bin/sh
# D45-I5 reproduction: a producer edit (dwDcoreDefaultParams MinCopy 12 -> 14) built the canonical way
# (single file, no VCS stamp) without regenerating rgProducerSums. usage: stale_table.sh SCRATCH OUTDIR
set -e
S=$1; O=$2; R=$(pwd); mkdir -p "$S/A" "$S/M" "$O"
cp zeros3.go go.mod "$S/A/"; cp zeros3.go go.mod "$S/M/"
python3 -I - "$S/M/zeros3.go" <<'PY'
import sys
p = sys.argv[1]; s = open(p).read(); old = "return dwDcoreParams{Window: 16, MinCopy: 12,"
assert s.count(old) == 1; open(p, "w").write(s.replace(old, "return dwDcoreParams{Window: 16, MinCopy: 14,"))
PY
for v in A M; do (cd "$S/$v" && CGO_ENABLED=0 go build -trimpath -o "$S/$v/zeros3" zeros3.go); done
cp testing-harnesses/deep-frontier/DF50/code/zeros3_df50pop_test.go.txt zeros3_df50pop_test.go
trap 'rm -f "$R/zeros3_df50pop_test.go"' EXIT
rm -rf "$S/store"; DF50_STORE="$S/store" go test -tags df50pop -run '^TestDF50Populate$' -count=1 . >/dev/null
opt() { env -u ZEROS3_PLAN_CACHE "$@" authority optimize -store "$S/store" -max-depth 2 2>/dev/null; }
opt "$S/A/zeros3" > "$O/A-warm.json"
opt "$S/M/zeros3" > "$O/M-cache.json"
opt env ZEROS3_PLAN_CACHE=off "$S/M/zeros3" > "$O/M-off.json"
python3 -I - "$O" <<'PY'
import json, sys, hashlib
o = sys.argv[1]
for n in ("A-warm", "M-cache", "M-off"):
    r = json.load(open(f"{o}/{n}.json"))
    ch = r.get("changes") or []
    print(n, "option hits/misses", (r.get("reuse") or {}).get("option_hits"), (r.get("reuse") or {}).get("option_misses"),
          "plan", hashlib.sha256(json.dumps(ch, sort_keys=True).encode()).hexdigest()[:16], "planned", (r.get("planned") or {}).get("bytes"))
PY
sha256sum "$S/A/zeros3.go" "$S/M/zeros3.go" "$S/A/zeros3" "$S/M/zeros3" | sed "s|$S/||"
