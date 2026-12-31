import re,sys,json,statistics
s=open(sys.argv[1]).read();assert '--- PASS: TestBacklogManifestDigestWhole4954' in s
v={}
for x in re.finditer(r'pair(\d+) stock=(true|false) manifest calls=(\d+) single=(\d+) multi=(\d+) encode ns=(\d+) whole=([0-9.]+)ms alloc=(\d+) put p95=([0-9.]+)ms',s):
 p,st,c,a,b,e,w,k,t=x.groups();v[(int(p),st=='true')]=dict(calls=int(c),single=int(a),multi=int(b),encodeNS=int(e),wholeNS=float(w)*1e6,allocated=int(k),p95NS=float(t)*1e6)
assert len(v)==6
o=[]
for p in range(3):
 a,b=v[p,True],v[p,False];assert [a[x] for x in ['calls','single','multi']]==[b[x] for x in ['calls','single','multi']]==[32,22,10]
 o.append(dict(pair=p,stock=a,candidate=b,stockEncodeShare=a['encodeNS']/a['wholeNS'],ratios={x:b[x]/a[x] for x in ['encodeNS','wholeNS','allocated','p95NS']}))
print(json.dumps(dict(pairs=o,medians={k:statistics.median(x['ratios'][k] for x in o) for k in o[0]['ratios']},stockMedianEncodeShare=statistics.median(x['stockEncodeShare'] for x in o)),indent=2))
