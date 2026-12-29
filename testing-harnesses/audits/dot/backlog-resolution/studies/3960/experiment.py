"""Exact published producer page geometry for shared-footer and header traversals.
Not a native benchmark. Exact source read requests inferred from stock owner
repPQOpen / repPQFile.Pages (head4 + tail8 + footer, header window min512/extent).
"""
import sys,json,pathlib,hashlib,struct,collections,random
p=pathlib.Path(__file__).resolve().parents[1];src=pathlib.Path(sys.argv[1])
receipt=json.loads((p/'3947/out/result.json').read_text())
scopes=json.loads((p/'3952/out/result.json').read_text())['scopes']
out=[]
for f in receipt['files']:
 if f['encoding']!='alp':continue
 raw=(src/f['file']).read_bytes();assert hashlib.sha256(raw).hexdigest()==f['sha']
 assert raw[:4]==raw[-4:]==b'PAR1';foot=struct.unpack('<I',raw[-8:-4])[0]+12
 chunks=collections.defaultdict(list)
 for pg in f['pages']:
  assert pg['length']-pg['body']<=512
  assert hashlib.sha256(raw[pg['offset']:pg['offset']+pg['length']]).hexdigest()==pg['sha']
  chunks[pg['g'],pg['c']].append(pg)
 hdr={}
 for k,v in chunks.items():
  assert all(a['offset']+a['length']==b['offset']for a,b in zip(v,v[1:]))
  end=v[-1]['offset']+v[-1]['length']
  hdr[k]=sum(min(512,end-q['offset'])for q in v)
 keys=sorted({(q['g'],q['c'],q['page'])for q in scopes if q['group']==f['group']})
 assert len(keys)>0 and all(k[:2]in chunks and k[2]<len(chunks[k[:2]]) for k in keys)
 for name,selection in [
    ('full-nonempty',keys),
    ('high-locality',keys[:min(24,len(keys))]),
    ('one-page-per-column',list({k[:2]:k for k in keys}.values())),
    ('uniform-24',random.Random(1069).sample(keys,min(24,len(keys))))]:
  counts=collections.Counter(k[:2]for k in selection)
  repeated=sum(hdr[k]*n for k,n in counts.items())
  single=sum(hdr[k]for k in counts)
  out.append(dict(file=f['file'],workload=name,pages=len(selection),column_chunks=len(counts),footer=foot,old_metadata=foot*len(selection)+repeated,shared_footer=foot+repeated,shared_footer_and_headers=foot+single,header_reuse=repeated-single,header_budget_entries=sum(len(chunks[k])for k in counts)))
assert len(out)==16
print(json.dumps(out,sort_keys=True,separators=(',',':')))
