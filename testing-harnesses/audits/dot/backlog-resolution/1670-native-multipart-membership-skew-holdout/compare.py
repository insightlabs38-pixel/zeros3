import re,statistics,collections,sys
d=collections.defaultdict(list)
for line in open(sys.argv[1]):
 if 'skew1670' not in line:continue
 f=dict(re.findall(r'(\w+)=([^\s]+)',line))
 key=(f['shape'],f.get('mix','cold-'+f.get('target','')) if 'mutate' not in line else 'mutate',f.get('stock',f.get('indexed')))
 d[key].append((int(f['ns']),int(f['alloc'])))
print('shape\tworkload\tstock_or_indexed\tn\tmedian_ms\tmedian_alloc')
for k,v in d.items():print('\t'.join((*k,str(len(v)),f'{statistics.median(x[0] for x in v)/1e6:.6f}',str(int(statistics.median(x[1] for x in v))))))
