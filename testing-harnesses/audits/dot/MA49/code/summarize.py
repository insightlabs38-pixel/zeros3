import csv,pathlib,re,statistics,sys
from collections import defaultdict
data=defaultdict(list)
prefix=sys.argv[1] if len(sys.argv)>1 else "bench"
for f in pathlib.Path("raw").glob(prefix+"-*.txt"):
    mode=f.stem.split("-")[1]
    for line in f.read_text().splitlines():
        m=re.match(r"BenchmarkMA49(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if m:
            case,n,b,a=m.groups()
            data[(case,mode)].append((float(n),int(b),int(a)))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow("case mode n median_ns min_ns max_ns B/op allocs/op".split())
for (case,mode),vals in sorted(data.items()):
    n,b,a=zip(*vals)
    w.writerow([case,mode,len(vals),statistics.median(n),min(n),max(n),statistics.median(b),statistics.median(a)])
