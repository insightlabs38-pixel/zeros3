#!/bin/sh
# F20 exact reconstruction per lane: every current and retained history version the trace implies is read in full
# and hashed (F19 read-back test), then verify -deep. usage: verify_lanes.sh LANES_DIR TRACE lane...
F=/home/user/f20; O=$1; T=$2; shift 2
for L in "$@"; do
  S=$F/run/$L
  F19_TRACE=$T F19_READ_STORE=$S F19_OUT=$O/read-$L.jsonl F19_LABEL=$L $F/bin2/f19read.test -test.run '^TestF19Read$' -test.count=1 -test.timeout 0 > $O/read-$L.log 2>&1
  r=$?
  $F/bin2/e0 verify -store $S -deep -json > $O/verify-$L.json 2> $O/verify-$L.err
  v=$?
  printf '%s\tread_rc=%s\tverify_rc=%s\t%s\n' "$L" "$r" "$v" "$(python3 -I -c "
import json,sys
m=e=s=o=0
for l in open('$O/read-$L.jsonl'):
    r=json.loads(l); o+=r['objects']; m+=r['mismatch']; e+=r['read_errors']; s+=r['state_errors']
print(f'objects={o} mismatch={m} read_errors={e} state_errors={s}')")"
done
