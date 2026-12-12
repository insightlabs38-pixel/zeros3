#!/usr/bin/env python3
"""Paired request-cost envelope for native experiment receipts.

Usage: python3 tradeoff.py paths/to/native.log ...
cost = fixed_ms * file_or_remote_calls + byte_transfer_ms.
This is a sensitivity calculation on observed logical/remote counters,
not a fit to physical I/O hardware or an estimate of handler-time causation.
"""
import decimal as dec
import pathlib
import re
import statistics as st
import sys

D=dec.Decimal

def pairs(path):
    groups={}
    lines=pathlib.Path(path).read_text().splitlines()
    for line in lines:
        if ' row ' not in line:
            continue
        z=dict(re.findall(r'(\w+)=([\w.-]+)',line.split(' row ',1)[1]))
        if not all(k in z for k in ('burst','mib','arm','pair','bytes')):
            continue
        key=(z.get('source','base'),int(z.get('width',4096)),int(z['mib']),int(z['burst']))
        group=groups.setdefault(key,{})
        pair=group.setdefault(int(z['pair']),{})
        arm=int(z['arm'])
        if arm in pair:
            raise ValueError(f'duplicate {key} pair {z["pair"]} arm {arm}')
        pair[arm]=(int(z.get('calls',z.get('gets',0))),int(z['bytes']),int(z['ns']))
    for key,g in sorted(groups.items()):
        trial=2 if 'LR577' in '\n'.join(lines[:10]) else 1
        d=[tuple(y-x for x,y in zip(p[0],p[trial],strict=True)) for p in g.values() if 0 in p and trial in p]
        if len(d)!=len(g):
            raise ValueError(f'unpaired {key}')
        yield key,d

def cost(c,b,rate,setup):
    return D(c)*setup + D(b)*D(8)/(D(rate)*D(1000))

def main(paths):
    for p in paths:
        print(p)
        for k,d in pairs(p):
            if 'LR579' not in p and k[-1] not in (0,3):
                continue
            cross=[D(-b)/D(c) for c,b,_ in d if c>0 and b<0]
            m=[st.median(r[i] for r in d) for i in range(3)]
            print(f'  {k}: pairs={len(d)} delta med calls/bytes/handler_ns={m}',end='')
            if cross:
                bc=st.median(cross)
                print(f' break-even bytes/call={bc:.1f}, ms at 100/1000 Mbit={bc*D(".00008"):.3f}/{bc*D(".000008"):.3f}',end='')
            print()
            for rate in (100,1000,8000):
                values=[f"{sum(cost(c,b,rate,D(s))<0 for c,b,_ in d)}/{len(d)}" for s in ('.01','.1','1','10','50')]
                print(f'    {rate} Mbit/s wins at .01/.1/1/10/50 ms per call: {" ".join(values)}')
if __name__=='__main__':
    main(sys.argv[1:])
