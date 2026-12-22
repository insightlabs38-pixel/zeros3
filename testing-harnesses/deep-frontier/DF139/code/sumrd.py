#!/usr/bin/env python3
"""sumrd.py FILE: medians over process runs of p50, p90 ms and CPU s of first reads, by family, size and arm"""
import re,sys,collections,statistics as st
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
    m=re.match(r'\s*(\d+) (\w+)-(\S+)\s+n=(\d+) p50 (\S+) p90 (\S+) p99 (\S+) ms cpu (\S+) s',l)
    if m: d[m[3],int(m[1]),m[2]].append([float(m[i]) for i in(5,6,8)])
for f,s in sorted({k[:2] for k in d}):
    print("%-10s %8s"%(f,s or "whole")," | ".join("%s p50 %.3f p90 %.3f cpu %.2f"%(a,*(st.median(x[i] for x in d[f,s,a]) for i in range(3))) for a in sorted(k[2] for k in d if k[:2]==(f,s))))
