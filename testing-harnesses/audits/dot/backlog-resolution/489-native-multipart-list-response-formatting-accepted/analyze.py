import collections,statistics,re,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if m:=re.search(r'kind=(\w+) query=(\S+) rep=(\d+) candidate=(\w+) wall_ns=(\S+) alloc_bytes=(\S+) mallocs=(\S+)',l):
  d[m[1],m[2],m[4]].append(tuple(float(v) for v in m.groups()[4:]))
for k,v in d.items(): print(k,[round(statistics.median(a),2) for a in zip(*v)])
