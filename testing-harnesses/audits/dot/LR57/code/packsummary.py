"""Quantify native CAS pack bytes with and without cross-component chunk reuse."""
import collections as C, csv, pathlib, sys
d=pathlib.Path(sys.argv[1])
physical={}
for l in (d/'physical.log').read_text().splitlines():
 a=l.split('\t')
 if a[0]=='input':physical[a[2]]=int(a[6])
p=C.defaultdict(list);chunks=C.defaultdict(dict)
for l in (d/'native-price.log').read_text().splitlines():
 a=l.split('\t'); typ=a[0]
 if typ not in ('price','chunk'):continue
 f,name,mode=a[1:4]
 if f=='physical_s2' and physical.get(name)!=1:f='physical_s2_predicted'
 if typ=='price':
  ln,payload,frame,desc,count,total=map(int,a[4:])
  p[f,mode].append((name,ln,payload,frame,desc,count,total))
 else:
  h,z=a[4:];z=int(z)
  if h in chunks[f,mode]:assert chunks[f,mode][h]==z
  chunks[f,mode][h]=z
header='family mode inputs raw payload record_bytes desc_bytes records priced_total distinct_chunks pooled_total'.split()
with (d/'native-price-summary.tsv').open('w') as f:
 w=csv.writer(f,delimiter='\t',lineterminator='\n'); w.writerow(header)
 for (fam,m),a in sorted(p.items()):
  v=chunks[fam,m]
  w.writerow([fam,m,len(a),*[sum(x[i] for x in a) for i in range(1,7)],len(v),sum(v.values())+sum(x[4] for x in a)])
