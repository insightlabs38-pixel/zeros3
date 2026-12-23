#!/bin/bash
# rd.sh RUN_A BIN_A RUN_B BIN_B OUT FAMILY..: read lab on each arm's own store, two interleaved rounds
S=$(dirname $(readlink -f $0)); ra=$1 a=$2 rb=$3 b=$4 o=$5; shift 5
for f in "$@"; do for r in 1 2; do for x in "$ra $a" "$rb $b"; do set -- $x; DF132_STORE=$S/runs/$1/$2-$f/store $S/bin/read-$2 -test.run DF132Read | grep READ | sed "s/^READ store */$2 $f $r /" >> $o; done; done; done
