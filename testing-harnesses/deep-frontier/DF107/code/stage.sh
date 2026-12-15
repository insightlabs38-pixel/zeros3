#!/bin/bash
# stage.sh FAM ARM STAGES: run STAGES on the kept store $W/stores/FAM.ARM (DF107_REUSE=1); output appended to its build file
set -u
fam=$1; arm=$2; stages=$3
W=${W:-/home/user/df107}; DATA=${DATA:-/home/user/df107data}
out=$W/raw/builds/$fam.$arm.txt
cd $W/wt-${arm:0:1}
{ echo "DF107REUSE stages=$stages bin=$(sha256sum $W/bin/$arm.test|cut -c1-12) start=$(date -u +%FT%TZ)"
  DF107_REUSE=1 DF107_MANIFEST=$DATA/$fam.tsv DF107_STAGES=$stages DF107_KEEP=$W/stores/$fam.$arm \
  $W/bin/$arm.test -test.run '^TestDF107Lab$' -test.v -test.timeout 3h 2>&1 | grep -E '^(DF107|---|FAIL|PASS|ok|panic|\s+zeros3)'
  echo "DF107END $(date -u +%FT%TZ)"; } >> $out 2>&1
