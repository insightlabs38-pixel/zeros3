#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF110Lab using bin/ARM.test; keep it in $W/stores/FAM.ARM.
# W defaults to /home/user/df110; DATA to /home/user/df110data. Output: $W/raw/builds/FAM.ARM.txt
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/home/user/df110}; DATA=${DATA:-/home/user/df110data}
out=$W/raw/builds/$fam.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd $W/wt-${arm:0:1}
{ echo "DF110BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin/${BIN:-$arm}.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF110_MANIFEST=$DATA/$fam.tsv DF110_POLICY=$pol DF110_STAGES=$stages DF110_KEEP=$st \
  $W/bin/${BIN:-$arm}.test -test.run '^TestDF110Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(DF110|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF110END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E "DF110(STAGE|BYTES|CHECK|TIME|STATE|FORMS)|FAIL|panic" $out | cut -c1-260
