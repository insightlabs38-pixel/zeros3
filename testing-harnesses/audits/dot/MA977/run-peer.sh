#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock; flock -w 1200 9
test "$(cat ma977/run.exit)" = 0
sha256sum -c ma977/raw/{base,candidate}.sha >ma977/raw/peer-binary-pins.txt
trap 'r=$?; echo "$r" >ma977/peer.exit.pending; mv ma977/peer.exit.pending ma977/peer.exit' EXIT
export GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB
for round in {0..3};do
 if ((round%2));then arms=(candidate base);else arms=(base candidate);fi
 for a in "${arms[@]}";do
  if grep -q 'MA977 target=0' "ma977/raw/$round-$a.log"; then continue; fi
  out="ma977/raw/peer-$round-$a.log"
  if [ -s "$out" ] && grep -q '^PASS$' "$out" && grep -q 'MA977 target=0' "$out";then continue;fi
  (cd ma977/"$a"; MA977_ARM="$a" "../$a.test" -test.short -test.v -test.run '^TestMA977StoredFanoutPeer$' -test.timeout=120s)>"$out.pending" 2>&1
  grep -q 'MA977 target=0' "$out.pending"
  mv "$out.pending" "$out"
 done
done
