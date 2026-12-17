#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF107Lab using bin/ARM.test; keep it in $W/stores/FAM.ARM.
# W defaults to /home/user/df107; DATA to /home/user/df107data. Output: $W/raw/builds/FAM.ARM.txt
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/home/user/df107}; DATA=${DATA:-/home/user/df107data}
out=$W/raw/builds/$fam.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd $W/wt-${arm:0:1}
{ echo "DF107BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF107_MANIFEST=$DATA/$fam.tsv DF107_POLICY=$pol DF107_STAGES=$stages DF107_KEEP=$st \
  $W/bin/$arm.test -test.run '^TestDF107Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(DF107|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF107END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E 'DF107(STAGE|BYTES|CHECK|TIME)|FAIL|panic' $out | cut -c1-220
