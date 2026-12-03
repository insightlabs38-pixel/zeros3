#!/bin/bash
# F15 prime/contract screen (dev): W=workdir with bin/prime.test and corpus/. Rows append to $W/raw/prime.jsonl.
# Later rows used the same harness with other modes: group:G[:cover] (solid groups), anchor:B, coverP/hybridP,
# cover:32768:K:D (k/d screen, prime_kd.jsonl); holdout rows (prime_holdout.jsonl) used F15_FAMILIES=<holdout>.
W=${W:?set W}; cd $W
M=${M:-none,pack,cover:32768:1024:8,coverS:32768:1024:8,coverP:256:64:4096,cover:131072:1024:8,cover:1048576:1024:8,obj,solid}
for f in ${FAMS:-jsonA npmA binA ts-js esb-elf bert rnd tgz}; do
  F15_CORPUS=$W/corpus F15_FAMILIES=$f F15_MODES=$M F15_OUT=${OUT:-$W/raw/prime.jsonl} ./bin/prime.test -test.run TestF15Prime -test.v -test.timeout 0 >> raw/prime.log 2>&1 || echo "FAIL $f" >> raw/prime.log
done
