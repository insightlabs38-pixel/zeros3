#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"; d="$(dirname "$r")"
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd lr330;sha256sum -c corpus.sha256)>lr330/corpus.log
while read -r fam old new;do
 python3 lr322/build.py "lr330/corpus/$new" "lr330/corpus/$old" "lr330/$fam"
 if ! test -s "lr330/$fam-changed/corp.tsv";then echo "missing changed cohort $fam";continue;fi
 python3 lr324/manifest.py "lr330/$fam-changed" "lr330/$fam.manifest"
 (cd lr324/source; F25_MANIFEST="$r/lr330/$fam.manifest" F25_STAGES=ogc F25_POLICY=deep F25_DUMP="$r/lr330/$fam-native" ../native.test -test.v -test.run '^TestF25Lab$' -test.count=1) >"lr330/$fam-native.log" 2>&1
 native_roots=$(awk -F '	' '$1 == "root" { n++ } END { print n+0 }' "lr330/$fam-native/index.tsv")
 if test "$native_roots" -lt 20; then printf '%s	%s
' "$fam" "$native_roots" >> lr330/missing-native.tsv; continue; fi
 python3 lr325/from_native.py "lr330/$fam-native" "lr330/$fam-exact"
 python3 lr326/build.py "lr330/$fam-exact" "lr330/$fam-screen"
 # Freeze comparison lanes before native coding. No selection among alternative caps.
 python3 - "$r/lr330/$fam-screen/manifest.json" "$r/lr330/$fam-exact/manifest.json" <<'PY'
import json, pathlib,sys,shutil
p,q=map(pathlib.Path,sys.argv[1:])
variants=[x for x in json.loads(p.read_text()) if x['name']=='group8x64']
for l in json.loads(q.read_text()):
    if l['name'] not in ('plain','shared'): continue
    variants.append(l)
    for g in l['groups']:
        n=g['component'];shutil.copy2(q.parent/n,p.parent/n)
p.write_text(json.dumps(variants))
PY
 LR321_INPUT="$r/lr330/$fam-screen" GOMAXPROCS=1 lr321/lr321.test -test.v -test.run '^TestLR321BoundedNativeComponents$' -test.count=2 >"lr330/$fam-screen.log" 2>&1
done <<'CASES'
curl curl-8.20.0.tar.gz curl-8.21.0.tar.gz
nginx nginx-1.26.0.tar.gz nginx-1.26.1.tar.gz
jq jq-1.7.1.tar.gz jq-1.8.0.tar.gz
CASES
