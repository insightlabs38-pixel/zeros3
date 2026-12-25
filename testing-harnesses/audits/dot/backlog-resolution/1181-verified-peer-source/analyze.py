import collections,sys
d=collections.defaultdict(list)
for l in open(sys.argv[1]):
 if 'peer1181 model=' in l:
  a=dict(x.split('=',1) for x in l.split('peer1181 ',1)[1].split());d[a['model'],a['mix'],int(a['cap'])].append(a)
assert len(d)==12 and all(len(v)==4 for v in d.values())
print('model mix cap hosts origin peer ranges fetched summed_local_peaks wall_ns origin_plus_range_ratio')
for k,v in sorted(d.items()):
 vals=[sum(int(x[f]) for x in v) for f in ['origin','peer','ranges','fetched','peak','wall_ns']]
 baseline=d[k[:2]+(0,)]
 b=sum(int(x['origin'])+int(x['ranges']) for x in baseline)
 assert vals[0]+vals[1]==vals[3]
 assert all(int(x['peak'])<=k[2] for x in v)
 print(*k,len(v),*vals,(vals[0]+vals[2])/b)
