import sys,re
for f in sys.argv[1:]:
    n=0; cpu=0; scan=0; cls=0; alloc=0; marks={}
    for l in open(f):
        if not l.startswith("F40PASS"): continue
        d=dict(kv.split("=",1) for kv in l.strip().split("\t") if "=" in kv)
        n+=1; cpu+=int(d["cpu_ms"]); scan+=int(d["scan_ms"]); cls+=int(d["classify_us"]); alloc+=int(d["alloc"])
        m=d["mark"].strip('"').split(":")[0]; marks[m]=marks.get(m,0)+1
    print(f.split("/")[-1], "passes",n,"pass_cpu_s",cpu/1000,"scan_s",scan/1000,"classify_s",cls/1e6,"alloc_GB",round(alloc/1e9,2),marks)
