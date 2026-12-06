from pathlib import Path
import re, statistics as st, sys
out={}
for f in sorted(Path(sys.argv[1]).glob("*.test.*.log")):
    name=f.name.split(".test.")[0]
    s=f.read_text()
    assert s.splitlines()[-1]=="PASS", f
    for row in s.splitlines():
        if not row.startswith("BenchmarkMA100NativeManaged/decode/"): continue
        m=re.match(r"BenchmarkMA100NativeManaged/decode/(\S+?)\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",row)
        if not m: raise ValueError(row)
        v, *data=m.groups()
        out.setdefault((v,name),[]).append(tuple(map(int,data)))
print("fixture\tmode\trepeats\tmedian_ms\tmin_ms\tmax_ms\tmedian_B\tmedian_allocs")
for (v,k),values in sorted(out.items()):
    a,b,c=map(list,zip(*values))
    print(v,k,len(values),f"{st.median(a)/1e6:.3f}",f"{min(a)/1e6:.3f}",f"{max(a)/1e6:.3f}",int(st.median(b)),int(st.median(c)),sep="\t")
