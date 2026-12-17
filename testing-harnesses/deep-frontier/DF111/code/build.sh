#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF111Lab using $W/bin-ARM.test; keep it in $W/stores/FAM.POLICY.ARM.
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/tmp/df111}
out=$W/raw/builds/$fam.$pol.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$pol.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd $W/wt-${arm:0:1}
{ echo "DF111BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin-$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF111_MANIFEST=$W/data/$fam.tsv DF111_POLICY=$pol DF111_STAGES=$stages DF111_KEEP=$st \
  $W/bin-$arm.test -test.run '^TestDF111Lab$' -test.v -test.timeout 4h 2>&1 | grep -E '^(DF111|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF111END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E 'DF111(STAGE|BYTES|CHECK|FORMS)|FAIL|panic' $out | cut -c1-300
