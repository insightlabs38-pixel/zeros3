import collections,re,statistics,sys
rows=collections.defaultdict(list)
for line in open(sys.argv[1]):
 if 'read1652 arm=' not in line:continue
 d=dict(re.findall(r'(\w+)=([^\s]+)',line))
 mode='ref' if d['file'].endswith('.ref') else 'raw'
 name=d['file'].rsplit('.',1)[0]
 rows[name,mode].append(d)
for name in sorted({x[0] for x in rows}):
 a,b=rows[name,'raw'],rows[name,'ref']
 assert len(a)==len(b)==4
 assert len({d['range_sha'] for d in a+b})==1 and len({d['selected'] for d in a+b})==1
 print(name,'range_sha',a[0]['range_sha'],'input_bytes',a[0]['input_logical'],b[0]['input_logical'],'median_ns',statistics.median(int(d['ns'])for d in a),statistics.median(int(d['ns'])for d in b),'median_alloc',statistics.median(int(d['alloc'])for d in a),statistics.median(int(d['alloc'])for d in b))
assert len(rows)==8
