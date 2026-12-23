#!/bin/bash
# holdout.sh W OUT: W has bin/{pin,df144,client}, spec/holdout.json and code/ (DF143's drv/run_arm.py, unchanged).
W=$1 OUT=$2; arms=(pin:pin df144:df144-a df144:df144-b)
for r in 0 1 2; do for b in 1 16; do for i in 0 1 2; do
  IFS=: read -r bin name <<<"${arms[$(((i+r)%3))]}"
  python3 -I $W/code/run_arm.py --bin $W/bin/$bin --client $W/bin/client --spec $W/spec/holdout.json --arm append --batch $b --work $W/work --label $name-b$b-r$r >>$OUT || echo "FAILED $name b$b r$r" >&2
done; done; done; echo done >&2
