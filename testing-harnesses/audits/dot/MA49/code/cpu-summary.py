import re, pathlib, collections, statistics
data=collections.defaultdict(list)
for f in pathlib.Path("raw").glob("cpurecheck-*.txt"):
    mode=f.stem.split("-")[1]
    for line in f.read_text().splitlines():
        m=re.match(r"BenchmarkMA49NativePlans/(\S+)\s+\d+\s+([.\d]+) ns/op\s+([.\d]+) cpu-ns/op\s+(\d+) B/op\s+(\d+) allocs/op",line)
        if m:
            case,wall,cpu,mem,alloc=m.groups()
            data[case,mode].append((float(wall),float(cpu),int(mem),int(alloc)))
print("case\tmode\tn\twall_ns\tcpu_ns\tcpu_min\tcpu_max\tB/op\tallocs/op")
assert len(data)==6
for (case,mode), summaries in sorted(data.items()):
    assert len(summaries)==3
    wall,cpu,mem,a=zip(*summaries)
    print(case,mode,len(wall),statistics.median(wall),statistics.median(cpu),min(cpu),max(cpu),statistics.median(mem),statistics.median(a),sep="\t")
