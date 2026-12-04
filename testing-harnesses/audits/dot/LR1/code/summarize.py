import collections
import re
import statistics
import sys

data = collections.defaultdict(list)
lane = None
for line in open(sys.argv[1]):
    header = re.match(r"# round=(\d+) lane=(\S+)", line)
    if header:
        run, lane = header.groups()
    row = re.match(r"^(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) MB/s\s+(\d+) B/op\s+(\d+) allocs/op", line)
    if row and lane:
        bench, ns, mb, size, alloc = row.groups()
        data[lane, bench].append((int(run), float(ns), float(mb), int(size), int(alloc)))

print("lane\tbenchmark\tn\tmedian_ns\tmin_ns\tmax_ns\tmedian_MBps\tmedian_bytes\tmedian_allocs\tmedian_paired_ns_ratio")
for (lane, bench), rows in sorted(data.items()):
    times = [x[1] for x in rows]
    base = {x[0]: x[1] for x in data.get(("base", bench), ())}
    ratios = [x[1] / base[x[0]] for x in rows if x[0] in base]
    print(lane, bench, len(rows), statistics.median(times), min(times), max(times),
          *(statistics.median(x[i] for x in rows) for i in (2, 3, 4)),
          f"{statistics.median(ratios):.4f}" if ratios else "-", sep="\t")
