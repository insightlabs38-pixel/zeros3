#!/usr/bin/env python3
"""Model metadata admitted from base-major work; no runtime/RSS model."""
from collections import Counter
import json
import random

def admit(xs, cap, mode):
    used=retained=dropped=0
    for op_count in xs:
        n=16*op_count
        if mode=="monotone":
            used+=n
            if used<=cap:
                retained+=n
            else:
                dropped+=op_count
        elif mode=="reserve":
            if n<=cap-used:
                retained+=n
                used+=n
            else:
                dropped+=op_count
        else:
            raise ValueError(mode)
    assert retained<=cap
    return retained,dropped

def main():
    k=random.Random(856)
    out={}
    for mode in ("stable","mixed","one-large","none-fits"):
        val=Counter()
        for _ in range(512):
            xs=[k.randint(1,48) for _ in range(64)]
            if mode=="mixed":
                xs=[n if i%11 else n*65 for i,n in enumerate(xs)]
            elif mode=="one-large":
                xs.insert(k.randrange(0,4),4096)
            elif mode=="none-fits":
                xs=[n+1000 for n in xs]
            cap=8192
            all_ops=sum(xs)
            m,d=admit(xs,cap,"monotone")
            r,e=admit(xs,cap,"reserve")
            assert r>=m and d>=e
            val.update(cases=1,raw_descriptor_bytes=56*all_ops,all_compact_bytes=16*all_ops,
                       compared_monotone_retained=m,reserved_retained=r,monotone_dropped_ops=d,reserved_dropped_ops=e)
        out[mode]=dict(val)
    print(json.dumps(out,indent=2))
if __name__=="__main__":
    main()
