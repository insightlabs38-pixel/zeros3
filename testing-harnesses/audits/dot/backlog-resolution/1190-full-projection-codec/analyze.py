import collections,statistics,sys,re
d=collections.defaultdict(dict)
for l in open(sys.argv[1]):
 if 'projfull1190 rows=' not in l:continue
 tail=l.split('projfull1190 ',1)[1];tail=re.sub(r'calls=\[[^]]*\]','',tail)
 r=dict(x.split('=',1)for x in tail.split());d[int(r['rows']),int(r['changed']),r['strict'],int(r['rot'])][int(r['arm'])]=r
assert len(d)==96 and all(len(v)==3 for v in d.values())
print('rows changed strict raw_total bitmap_total gzip_total bitmap_ratio gzip_ratio bitmapCPU gzipCPU')
for k in sorted({a[:3] for a in d}):
 z=[v for y,v in d.items() if y[:3]==k];r=z[0];base=sum(int(r[0][f])for f in ('req','raw','mac'))
 bm=sum(int(r[1][f])for f in ('req','modeled','mac'));gz=sum(int(r[2][f])for f in ('req','modeled','mac'))
 assert all(v[i]['raw']==v[0]['raw'] and v[i]['req']==v[0]['req'] and v[i]['rounds']==v[0]['rounds'] and v[i]['edits']==v[0]['edits'] for v in z for i in (1,2))
 print(*k,base,bm,gz,round(bm/base,3),round(gz/base,3),*[round(statistics.median(int(v[i]['cpu_ns'])/max(1,int(v[0]['cpu_ns'])) for v in z),3)for i in (1,2)])
