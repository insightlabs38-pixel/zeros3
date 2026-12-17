#!/bin/bash
# build.sh FAM POLICY STAGES ARM: build a store with TestDF116Lab (bin/ARM.test) into $W/stores/FAM.POL.ARM;
# output $W/raw/builds/FAM.POL.ARM.txt. W defaults to /home/user/df116, DATA to /home/user/df116data.
set -u
fam=$1; pol=$2; stages=$3; arm=$4
W=${W:-/home/user/df116}; DATA=${DATA:-/home/user/df116data}
out=$W/raw/builds/$fam.$pol.$arm.txt; mkdir -p $(dirname $out)
st=$W/stores/$fam.$pol.$arm; rm -rf "$st"; mkdir -p "$(dirname $st)"
mkdir -p $W/run && cd $W/run
{ echo "DF116BUILD fam=$fam pol=$pol stages=$stages arm=$arm bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF116_MANIFEST=$DATA/$fam.tsv DF116_POLICY=$pol DF116_STAGES=$stages DF116_KEEP=$st \
  $W/bin/$arm.test -test.run '^TestDF116Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(DF116|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF116END $(date -u +%FT%TZ)"; } > $out 2>&1
grep -E "DF116(STAGE|BYTES|CHECK|STATE|FORMS)|FAIL|panic" $out | cut -c1-260
