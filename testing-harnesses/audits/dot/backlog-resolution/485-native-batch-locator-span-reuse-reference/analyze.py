import collections,statistics,re,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'runs=(\d+) mode=(\w+) rep=(\d+) candidate=(\w+) reads=(\d+) ns_per_query=(\S+) bytes_per_query=(\S+) allocs_per_query=(\S+)',l):
  d[m[1],m[2],m[4]].append(tuple(float(v) for v in m.groups()[4:]))
for k,v in d.items(): print(k, 'median', [round(statistics.median(a),3) for a in zip(*v)], 'ns_range',min(a[1] for a in v),max(a[1] for a in v))
