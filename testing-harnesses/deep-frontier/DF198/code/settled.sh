#!/bin/bash
# settled.sh SET [RAW]: sizes at rest of the stores life.py left, on copies: as they are, repacked, and for the blobs of the incumbent the
# strongest exact form of the pin (canonical recipes, archive profile). MB of 10^6 bytes, CPU seconds.
cd $S; b=st/$1-${2:-1}; TIMEFORMAT="%U"; du_() { du -s --block-size=1000 $1 | awk '{printf "%.1f",$1/1000}'; }
one() { # NAME SOURCE BIN steps
 n=$1; rm -rf $b/$n; cp -a $b/$2 $b/$n; c=$( { time ( shift 3; for s in "$@"; do eval "$s" >> $b/$n.log 2>&1 || echo "FAILED $s" >&2; done ) ; } 2>&1 ); echo "$set $1 $n $(du_ $b/$n) MB cpu $c"; }
set=$1
echo "$1 as left: pin $(du_ $b/pin) new $(du_ $b/new)"
one pin-repack pin ./z-pin "./z-pin gc -store $b/pin-repack -apply" "./z-pin repack -store $b/pin-repack -apply -recompress -max-live-percent 100" "./z-pin gc -store $b/pin-repack -apply" &
one new-repack new ./z "./z gc -store $b/new-repack -apply" "./z repack -store $b/new-repack -apply -recompress -max-live-percent 100" "./z gc -store $b/new-repack -apply" &
wait
[ -n "$NOCANON" ] || one pin-canon pin ./z-pin "./z-pin authority optimize -store $b/pin-canon -apply -canonical -archive -profile archive" "./z-pin gc -store $b/pin-canon -apply" "./z-pin repack -store $b/pin-canon -apply -recompress -max-live-percent 100" "./z-pin gc -store $b/pin-canon -apply"
