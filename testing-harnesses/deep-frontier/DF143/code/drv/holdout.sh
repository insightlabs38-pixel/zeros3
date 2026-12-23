#!/bin/bash
# holdout.sh W OUT: arms are bin:clientarm:name, rotated each round.
W=$1 OUT=$2; arms=(pin:obj:pin-obj f49:append:f49 tail:append:tail new:append:df143-a new:obj:df143-obj new:append:df143-b)
for r in 0 1 2; do for b in 16 256 0 1; do for i in 0 1 2 3 4 5; do
  IFS=: read -r bin arm name <<<"${arms[$(((i+2*r+r)%6))]}"
  python3 -I $W/code/drv/run_arm.py --bin $W/bin/$bin --client $W/bin/client --spec $W/spec/holdout.json --arm $arm --batch $b --work $W/work --label $name-b$b-r$r >>$OUT || echo "FAILED $name b$b r$r" >&2
done; done; done; echo done >&2
