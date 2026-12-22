#!/bin/bash
# F48: two `handoff adopt -source S` processes race from two copies of one image; exactly one may publish a store.
# usage: concurrent_adopt.sh STORE_DIR N ZEROS3_BIN
SRC=$1; N=$2; C=$3; W=/tmp/f48-concurrent-adopt
one=0; both=0; none=0
for i in $(seq 1 $N); do
  rm -rf $W; mkdir -p $W
  cp -a $SRC $W/S
  $C handoff seal -store $W/S -image $W/I > /dev/null || exit 1
  cp -a $W/I $W/I2
  $C handoff adopt -image $W/I -dest $W/D1 -source $W/S > $W/a1 2>&1 &
  p1=$!
  $C handoff adopt -image $W/I2 -dest $W/D2 -source $W/S > $W/a2 2>&1 &
  p2=$!
  wait $p1; wait $p2
  n=0; [ -d $W/D1 ] && n=$((n+1)); [ -d $W/D2 ] && n=$((n+1))
  case $n in 1) one=$((one+1));; 2) both=$((both+1));; *) none=$((none+1));; esac
  [ $i -eq 1 ] && grep -h "zeros3:" $W/a1 $W/a2
done
echo "concurrent adopt x$N: exactly one adopted $one, both $both, none $none"
rm -rf $W
