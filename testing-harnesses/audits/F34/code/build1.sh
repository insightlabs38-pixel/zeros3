#!/bin/bash
# build1.sh FAM POLICY STAGES TAG: build a store with TestF34Lab (no timed reads); keep it in /home/user/f34/stores/FAM.POLICY.TAG
# env: BIN (default bin/f34lab.pin.test), DATA (default /home/user/f34/data); any ZEROS3_* switches pass through.
set -u
fam=$1; pol=$2; stages=$3; tag=$4
BIN=${BIN:-/home/user/f34/bin/f34lab.pin.test}; DATA=${DATA:-/home/user/f34/data}
out=/home/user/f34/stage/raw/builds/$fam.$pol.$tag.txt; mkdir -p $(dirname $out)
st=/home/user/f34/stores/$fam.$pol.$tag; rm -rf "$st"; mkdir -p "$(dirname $st)"
cd /home/user/f34/lab
{ echo "F34BUILD fam=$fam pol=$pol stages=$stages tag=$tag bin=$(sha256sum $BIN|cut -c1-12) env=$(env | grep -E '^ZEROS3_' | tr '\n' ' ') start=$(date -u +%FT%TZ)"
  F34_MANIFEST=$DATA/$fam.tsv F34_POLICY=$pol F34_STAGES=$stages F34_KEEP=$st F34_NOREADS=1 ZEROS3_CHUNK_CACHE_MIB=${CACHE:-32} \
  /home/user/f34/bin/ptime $BIN -test.run '^TestF34Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(F34|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "F34END $(date -u +%FT%TZ)"; } > $out 2>&1
du -sb $st | cut -f1 >> $out
grep -E 'F34SNAP|F34TIME|F34STAGE|FAIL|panic' $out | cut -c1-200 | head -12
