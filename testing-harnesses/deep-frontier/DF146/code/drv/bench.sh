#!/bin/bash
# bench.sh LAB SPEC OUT ROUNDS "BATCHES" MOST: arms are bin:arm:id:name, interleaved and rotated every round.
L=$1 SPEC=$2 OUT=$3; H=$(dirname "$0")
arms=(pin:append:none:pin-append df146:append:none:append-a df146:append:op:append-op df146:append:aid:append-aid
  df146:append:robj:append-robj df146:append:none:append-b pin:obj:none:pin-obj df146:obj:none:obj-a df146:obj:op:obj-op
  df146:obj:robj:obj-robj df146:obj:none:obj-b df146:latest:none:latest df146:latest:op:latest-op)
n=${#arms[@]}
for ((r = 0; r < $4; r++)); do for b in $5; do for ((i = 0; i < n; i++)); do
  IFS=: read -r bin arm id name <<<"${arms[$(((i + 5 * r) % n))]}"
  [ $id = op ] && again=--again || again=
  python3 -I $H/run_arm.py --bin $L/bin/$bin --client $L/bin/client --spec $SPEC --work $L/work --name $name --arm $arm --id $id --batch $b --most $6 --round $r $again >>$OUT || echo "FAILED $name b$b r$r" >&2
done; done; done
echo done >&2
