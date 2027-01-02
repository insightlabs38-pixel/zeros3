from pathlib import Path
import hashlib,json,sys,runpy,contextlib,io
root=Path(sys.argv[1]);out=Path(sys.argv[2]);sys.argv=['reference.py',str(root)]
with contextlib.redirect_stdout(io.StringIO()) as receipt:
 ns=runpy.run_path('studies/5602/reference.py')
assert '105' in receipt.getvalue() and '106' in receipt.getvalue()
rows=[];pool=[]
for sub in ['rdf-n-triples/syntax','rdf-n-quads/syntax','rdf-n-triples/c14n']:
 for name,typ,result,d in ns['datasets'](sub):
  b=(d/name).read_bytes();nq=name.endswith('.nq');a,ok=ns['parse'](ns['oxparse'],b,nq);c,ok2=ns['parse'](ns['cvparse'],b,nq)
  if not(ok and ok2 and a==c and 'Negative' not in typ):continue
  scope=sub+'/'+name
  vals=sorted(a,key=repr)
  rows.append({'scope':scope,'input_sha256':hashlib.sha256(b).hexdigest(),'quads':vals})
  pool.extend(q[2] for q in vals if q[2][0]=='T')
assert len(rows)==55 and len(pool)==16
# Actual producer terms in generated independent reifier controls.
for n in (1,16,128,1024):
 vals=[(('I',f'urn:reference:reifier:{i}'),('I',ns['RDF']+'reifies'),pool[i%len(pool)],None)for i in range(n)]
 rows.append({'scope':f'generated-reuse-{n}','input_sha256':'','quads':vals})
payload=json.dumps(rows,ensure_ascii=False,separators=(',',':'),sort_keys=True).encode()+b'\n'
out.write_bytes(payload)
print('actual cases',55,'real triple occurrences',16,'generated groups',4,'bytes',len(payload),'sha256',hashlib.sha256(payload).hexdigest())
