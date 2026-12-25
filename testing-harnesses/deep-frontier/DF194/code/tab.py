import sys,re,collections,statistics as st
for f in sys.argv[1:]:
    g=collections.OrderedDict(); n=collections.Counter()
    for i,l in enumerate(open(f)):
        m=re.match(r"TRACE (\S+)\s+zipf (\S+) size (\S+) min (\S+) ref \S*: cpu\s+(\d+) us, wall mean\s+(\d+) p50\s+(\d+) p90\s+(\d+) p99\s+(\d+), alloc (\d+)",l)
        a=m[1]; row=(m[3],m[4],m[2]); g.setdefault(row,collections.OrderedDict())
        if a=="pin:pin-hold":
            n[row]+=1
            if n[row]%2==0 and "a3:pin-hold" in g[row]: a="A/A"
        g[row].setdefault(a,[]).append([int(x) for x in m.groups()[4:]])
    print("##",f.split("/")[-1]); print("size min zipf | arm | cpu mean p50 p90 p99 us, alloc KB (medians)")
    for r,arms in g.items():
        for a,v in arms.items(): print(" ".join(r).ljust(14),a.ljust(13),*[f"{st.median(c):6.0f}" for c in zip(*v)])
