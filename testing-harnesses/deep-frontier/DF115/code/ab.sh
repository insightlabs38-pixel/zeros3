#!/bin/bash
# ab.sh BIN FILE...: interleaved memo off/on (off twice: A/A) for serial 4 KiB/64 KiB/1 MiB and cold random 4 KiB/64 KiB.
# Each run is its own process (a cold memo); every read is checked byte for byte against the original file.
bin=$1; shift
for f in "$@"; do for arm in 0 1 0 1; do
  DF115_MEMO=$arm DF115_SERIAL=1 DF115_FILES=$f DF115_WHOLE=0 DF115_N=0 DF115_SIZES=4096,65536,1048576 $bin -test.run TestDF115PQ 2>&1 | grep -E 'SERIAL|FAIL'
  DF115_MEMO=$arm DF115_FILES=$f DF115_WHOLE=2 DF115_N=48 DF115_SIZES=4096,65536 $bin -test.run TestDF115PQ 2>&1 | grep -E 'RANGE|WHOLE|FAIL'
done; done
