import pathlib,re,statistics,sys,collections
prefix=sys.argv[1]
data=collections.defaultdict(list)
for f in pathlib.Path("raw").glob(prefix+"-*.txt"):
 mode=f.stem.split("-")[1]
 for l in f.read_text().splitlines():
  m=re.match(r"BenchmarkMA50(\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
  if m:
   case,ns,mem,alloc=m.groups(); data[case,mode].append((float(ns),int(mem),int(alloc)))
print("case\tmode\tn\tmedian_ns\tmin_ns\tmax_ns\tB/op\tallocs/op")
for (case,mode),v in sorted(data.items()):
 ns,mem,alloc=zip(*v)
 print(case,mode,len(v),statistics.median(ns),min(ns),max(ns),statistics.median(mem),statistics.median(alloc),sep="\t")
