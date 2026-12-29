"""Actual compressed ALP page decode versus selected vector source geometry."""
import sys,pathlib,json,hashlib,collections,statistics
import pyarrow as pa
from fastparquet import cencoding
sha=lambda v:hashlib.sha256(v).hexdigest()
base=pathlib.Path(__file__).resolve().parents[1]
receipt=json.loads((base/'3947/out/result.json').read_text())
scopes=json.loads((base/'3948/out/scopes.json').read_text())
src=pathlib.Path(sys.argv[1]);results=[];checks=[]
for group in (32768,65536):
 raw,comp=[next(f for f in receipt['files']if f['group']==group and f['encoding']=='alp'and f['codec']==c)for c in ('uncompressed','zstd(3)')]
 a,b=(src/raw['file']).read_bytes(),(src/comp['file']).read_bytes();assert sha(a)==raw['sha']and sha(b)==comp['sha']
 assert len(raw['pages'])==len(comp['pages'])
 by={};ords=collections.Counter()
 for p,q in zip(raw['pages'],comp['pages']):
  assert all(p[k]==q[k]for k in ('g','c','start','end','encoding'))
  x=a[p['offset']:p['offset']+p['length']];y=b[q['offset']:q['offset']+q['length']]
  assert sha(x)==p['sha']and sha(y)==q['sha']
  h=cencoding.ThriftObject.from_buffer(x,'PageHeader');u=cencoding.ThriftObject.from_buffer(y,'PageHeader');hx,hy=h.to_bytes(),u.to_bytes()
  assert x.startswith(hx) and y.startswith(hy)
  decoded=pa.Codec('zstd').decompress(y[len(hy):],u.uncompressed_page_size).to_pybytes()
  assert decoded==x[len(hx):] and len(decoded)==h.uncompressed_page_size
  k=(p['g'],p['c']);ord=ords[k];ords[k]+=1
  by[(*k,ord)]=(p,q,decoded,hx,hy)
  checks.append(dict(group=group,g=k[0],c=k[1],page=ord,plain_page_bytes=len(x),compressed_page_bytes=len(y),decoded_bytes=len(decoded),decoded_sha=sha(decoded)))
 for s in scopes:
  if s['file']!=raw['file']or not s['rows']:continue
  p,q,d,hx,hy=by[s['g'],s['c'],s['page']]
  at=s['vector_offset']-p['offset']-len(hx);n=s['vector_bytes'];assert 0<=at and at+n<=len(d)
  results.append(dict(group=group,g=s['g'],c=s['c'],page=s['page'],vector=s['vector'],rows=s['rows'],selected_vector_bytes=n,selected_body_sha=sha(d[at:at+n]),decoded_vector_offset=at,compressed_payload_offset=q['offset']+len(hy),compressed_payload_bytes=q['length']-len(hy),compressed_page_bytes=q['length'],decoded_page_bytes=len(d),raw_page_bytes=p['length'],raw_vector_overfetch_ratio=p['length']/n,compressed_page_overfetch_ratio=q['length']/n))
assert len(checks)==373 and len(results)==993
print(json.dumps(dict(pages=checks,scopes=results),sort_keys=True,separators=(',',':')))
