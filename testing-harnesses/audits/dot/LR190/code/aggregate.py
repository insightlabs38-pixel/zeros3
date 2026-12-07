import collections,re,statistics,sys
print("file\tpanel\tsamples\tns_op\tstored_or_read_B")
for path in sys.argv[1:]:
    rows=collections.defaultdict(list)
    for l in open(path):
        m=re.match(r"BenchmarkLR190(?:RankPoint|FilePoint)/(\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) (?:stored_B|read_B/op)",l)
        if m:rows[m[1]].append(tuple(map(float,m.groups()[1:])))
    for k,v in sorted(rows.items()):
        assert len(v)==5
        print(path.rsplit("/",1)[-1],k,len(v),*(statistics.median(c) for c in zip(*v)),sep="\t")
