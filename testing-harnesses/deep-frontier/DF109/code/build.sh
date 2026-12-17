#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF109Lab using bin/ARM.test; keep it in $W/stores/FAM.POLICY.ARM.
# W defaults to /tmp/df109 (manifests in $W/data/FAM.tsv). Output: $W/raw/builds/FAM.POLICY.ARM.txt
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/tmp/df109}
out=$W/raw/builds/$fam.$pol.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$pol.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd $W/wt-${arm:0:1}
{ echo "DF109BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF109_MANIFEST=$W/data/$fam.tsv DF109_POLICY=$pol DF109_STAGES=$stages DF109_KEEP=$st \
  $W/bin/$arm.test -test.run '^TestDF109Lab$' -test.v -test.timeout 4h 2>&1 | grep -E '^(DF109|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF109END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E 'DF109(STAGE|BYTES|CHECK|SUB)|FAIL|panic' $out | cut -c1-260
