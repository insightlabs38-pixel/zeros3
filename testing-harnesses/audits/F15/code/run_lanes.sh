#!/bin/bash
# F15 lane stores: TestF15Build (engine write path) per family, then TestF15Lanes receipts. W=workdir with
# bin/p.test (go test -c -tags f15bench) and corpus/ (fetch_panel.py output). Stores land in $W/fx/<family>/<lane>.
W=${W:?set W}; export ZEROS3_B6_FX=$W/fx ZEROS3_B6_CORPUS=$W/corpus
for F in ${FAMS:-ts-js esb-elf npmA jsonA binA bert rnd tgz}; do
  ZEROS3_B6_FAMILIES=$F $W/bin/p.test -test.run '^TestF15Build$' -test.v 2>&1 | grep -E 'family|FAIL|panic'
  ZEROS3_B6_FAMILIES=$F ZEROS3_B6_OUT=$W/raw/lanes.jsonl ZEROS3_B6_LANES=${LANES:-cdc,def-archive} $W/bin/p.test -test.run '^TestF15Lanes$' -test.v -test.timeout 0 2>&1 | grep -E 'family|FAIL|panic'
done
