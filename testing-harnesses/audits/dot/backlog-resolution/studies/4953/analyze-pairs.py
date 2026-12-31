"""Matched service receipts; no promotion on kernel-only allocation."""
import re,json,sys,statistics
text=open(sys.argv[1]).read();assert re.search(r'^--- PASS: TestMA13PairedReplayAdmission4953 ',text,re.M),'missing actual focused pass'
def ns(s):
 scale={'ns':1,'µs':1000,'us':1000,'ms':1000000,'s':1000000000,'m':60000000000}
 return sum(float(v)*scale[u] for v,u in re.findall(r'([0-9.]+)(ns|µs|us|ms|s|m)',s))
records={}
for m in re.finditer(r'pair=(\d+) stock=(true|false) admission calls=(\d+) ns=(\d+) total alloc bytes=(\d+) elapsed=(\S+) median=(\S+) p95=(\S+)',text):
 i,stock,c,t,a,e,med,p=m.groups();records[(int(i),stock=='true')]=dict(calls=int(c),admissionNS=int(t),allocated=int(a),elapsedNS=ns(e),medianNS=ns(med),p95NS=ns(p))
assert len(records)==6,records
ratios=[]
for i in sorted(set(k[0] for k in records)):
 a,b=records[(i,True)],records[(i,False)]
 assert a['calls']==b['calls'] and a['calls']>0,('admission path changed',i,a,b)
 ratios.append(dict(pair=i,stock=a,candidate=b,stockAdmissionShare=a['admissionNS']/a['elapsedNS'],savedAdmissionNS=a['admissionNS']-b['admissionNS'],ratios={x:b[x]/a[x] for x in ('admissionNS','allocated','elapsedNS','medianNS','p95NS')}))
print(json.dumps(dict(pairs=ratios,medians={x:statistics.median(p['ratios'][x] for p in ratios) for x in ratios[0]['ratios']},stockMedianAdmissionShare=statistics.median(x['stockAdmissionShare'] for x in ratios)),indent=2))
