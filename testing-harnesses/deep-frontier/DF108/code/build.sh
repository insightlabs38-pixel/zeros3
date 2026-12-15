#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF108Lab using bin/ARM.test; keep it in $W/stores/FAM.ARM.
# W defaults to /home/user/df108; DATA to /home/user/df108data. Output: $W/raw/builds/FAM.ARM.txt
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/home/user/df108}; DATA=${DATA:-/home/user/df108data}
out=$W/raw/builds/$fam.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd $W/wt-${arm:0:1}
{ echo "DF108BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF108_MANIFEST=$DATA/$fam.tsv DF108_POLICY=$pol DF108_STAGES=$stages DF108_KEEP=$st \
  $W/bin/$arm.test -test.run '^TestDF108Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(DF108|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF108END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E "DF108(STAGE|BYTES|CHECK|TIME|STATE|FORMS)|FAIL|panic" $out | cut -c1-260
