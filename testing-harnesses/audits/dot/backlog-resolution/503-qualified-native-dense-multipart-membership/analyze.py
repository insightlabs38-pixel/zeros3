import re,statistics,collections,sys
d=collections.defaultdict(list)
def ms(v):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if v.endswith(u):return float(v[:-len(u)])*k
for l in open(sys.argv[1]):
 if m:=re.search(r'shape=(\w+) round=(\d+) candidate=(\w+) offered_reads=(\d+) completed_reads=(\d+) offered_writes=(\d+) completed_writes=(\d+) writer_p50=(\S+) writer_p95=(\S+) writer_p99=(\S+) writer_queue_p95=(\S+) reader_p95=(\S+) reader_queue_p95=(\S+) elapsed=(\S+) core_seconds=(\S+)',l):
  assert m[4]==m[5] and m[6]==m[7];d[m[1],m[3]].append(tuple(ms(v) for v in m.groups()[7:14])+(float(m[15]),))
for k,v in d.items():
 print(k,len(v),'median p50,p95,p99,wqueue,r95,rqueue,wall,CPU',[round(statistics.median(a),3) for a in zip(*v)],'writer95range',[round(x[1],3) for x in v])
