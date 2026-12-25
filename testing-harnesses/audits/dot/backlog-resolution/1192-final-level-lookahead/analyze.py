import sys,collections,statistics,re
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'projlook1192 rows=' not in l:continue
 t=re.sub(r'calls=\[[^]]*\]','',l.split('projlook1192 ',1)[1])
 r=dict(x.split('=',1)for x in t.split());d[int(r['rows']),int(r['change']),r['strict'],int(r['rot'])][int(r['arm'])]=r
assert len(d)==96 and all(len(v)==2 for v in d.values())
print('rows changes strict stock_rounds speculative_rounds stock_bytes speculative_bytes ratio cpu_ratio crossover_ms_100mbit')
for k in sorted({a[:3] for a in d}):
 z=[v for y,v in d.items() if y[:3]==k];v=z[0]
 a,b=v[0],v[1];ra,rb=int(a['rounds']),int(b['rounds']);ba,bb=int(a['bytes']),int(b['bytes'])
 assert all(y[0]['bytes']==a['bytes'] and y[1]['bytes']==b['bytes'] and y[0]['edits']==y[1]['edits'] for y in z)
 # Nominal single shared 100Mbit/s payload, no HTTP, one RTT per round.
 cross=(bb-ba)*8/100000/ (ra-rb) if ra>rb else float('inf')
 print(*k,ra,rb,ba,bb,round(bb/ba,3),round(statistics.median(int(y[1]['cpu_ns'])/max(1,int(y[0]['cpu_ns'])) for y in z),3),round(cross,3))
