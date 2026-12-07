import collections, re, statistics, sys
for path in sys.argv[1:]:
    rows = collections.defaultdict(list)
    for line in open(path):
        if line.startswith("LR187 "):
            _, roots, levels, packs, arm, ns, alloc = line.split()
            rows[f"{roots}/{levels}/{packs}/{arm}"].append((int(ns),int(alloc)))
        else:
            m = re.match(r"Benchmark(LR187.*?)/(\S+?)(?:-\d+)?\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", line)
            if m:
                name, panel, *values = m.groups()
                rows[panel].append(tuple(map(int,values)))
    print("file\tkey\tsamples\tns_op\tbytes_op\tallocs_op_if_go_bench")
    for key, samples in sorted(rows.items()):
        print(path.split("/")[-1], key, len(samples), *(statistics.median(c) for c in zip(*samples)), sep="\t")
