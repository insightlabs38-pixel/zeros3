import collections,sys
d=collections.defaultdict(list)
for line in open(sys.argv[1]):
 if 'footer1179 delay=' in line:
  r=dict(t.split('=',1) for t in line.split('footer1179 ',1)[1].split());d[r['delay'],r['width'],r['phase']].append(r)
assert len(d)==30 and all(len(rs)==6 for rs in d.values())
print('delay width phase files native_reads logical_bytes gets origin_bytes diskhits diskskips wall_ns alloc')
for k,rs in sorted(d.items(),key=lambda t:(int(t[0][0]),int(t[0][1]),t[0][2])):
 print(*k,len(rs),*(sum(int(r[f]) for r in rs) for f in ('native','logical','gets','bytes','diskhits','diskskips','wall_ns','alloc')))
assert all(int(r['diskskips'])==0 for rs in d.values() for r in rs)
