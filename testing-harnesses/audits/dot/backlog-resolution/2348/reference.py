"""Factoring actual declared native qualification input receipts.
Not a syscall trace or execution equivalence proof.
"""
from pathlib import Path
import collections,hashlib,json,sys,time,zlib
d=Path(sys.argv[1]);src=Path(sys.argv[2]);receipts=json.loads((d/'verified-inputs.json').read_text())
sha=lambda p:hashlib.sha256(p).hexdigest()
wire=lambda v:json.dumps(v,separators=(',',':'),ensure_ascii=True).encode()
rows=[]
for r in receipts:
 if not r['matched']:continue
 p=src/str(r['id'])/'out/inputs.sha256';raw=p.read_bytes()
 assert hashlib.sha1(b'blob '+str(len(raw)).encode()+b'\0'+raw).hexdigest()==r['actual']
 vals=[]
 for line in raw.decode().splitlines():
  digest,path=line.split(maxsplit=1);assert len(digest)==64 and all(x in '0123456789abcdef' for x in digest)
  vals.append([Path(path).name,digest])
 rows.append({'id':r['id'],'source_blob':r['actual'],'receipt_sha256':sha(raw),'inputs':vals})
assert len(rows)>=24
def atom(rows):
 atoms=sorted({tuple(x) for r in rows for x in r['inputs']});index={a:i for i,a in enumerate(atoms)}
 return {'atoms':atoms,'tasks':[[r['id'],r['source_blob'],r['receipt_sha256'],[index[tuple(x)] for x in r['inputs']]] for r in rows]}
def expand_atom(x):
 return [{'id':r[0],'source_blob':r[1],'receipt_sha256':r[2],'inputs':[list(x['atoms'][i]) for i in r[3]]} for r in x['tasks']]
def group(rows):
 # Shared context is the exact intersection of selected declared dependency
 # tuples among tasks with the same *actual* owner + producer guard + helper.
 # Per-task order is encoded explicitly: no path guessing or context-only proof.
 groups=collections.defaultdict(list)
 for r in rows:
  context=tuple(tuple(x) for x in r['inputs'] if x[0] in ('zeros3.go','producer_guard_test.go','producer_guard227_test.go','producer_guard231_test.go','owner_helpers1467_test.go','owner_helpers_test.go'))
  groups[context].append(r)
 out=[]
 for _,rs in sorted(groups.items()):
  # Only share identities proven present in every task in this exact group.
  shared=sorted(set.intersection(*(set(tuple(v) for v in r['inputs']) for r in rs)))
  index={x:i for i,x in enumerate(shared)}
  out.append({'shared':shared,'tasks':[[r['id'],r['source_blob'],r['receipt_sha256'],[index[tuple(v)] if tuple(v) in index else v for v in r['inputs']]] for r in rs]})
 return out
def expand_group(out):
 rows=[]
 for g in out:
  for r in g['tasks']:
   rows.append({'id':r[0],'source_blob':r[1],'receipt_sha256':r[2],'inputs':[list(g['shared'][v]) if isinstance(v,int) else v for v in r[3]]})
 return sorted(rows,key=lambda r:r['id'])
def size(v):b=wire(v);return [len(b),len(zlib.compress(b,1)),len(zlib.compress(b,6))]
results=[]
for n in (min(24,len(rows)),min(48,len(rows)),len(rows)):
 r=rows[:n];a=atom(r);g=group(r)
 assert expand_atom(a)==r and expand_group(g)==r
 baseline=sum(len(zlib.compress(wire(x),1)) for x in r)
 start=time.monotonic_ns()
 for _ in range(100):assert expand_group(g)==r
 elapsed=(time.monotonic_ns()-start)//100
 results.append({'tasks':len(r),'declared_input_rows':sum(len(x['inputs']) for x in r),'unique_identity_rows':len(a['atoms']),'groups':len(g),'largest_group':max(len(x['tasks']) for x in g),'flat_raw_z1_z6':size(r),'dictionary_raw_z1_z6':size(a),'context_raw_z1_z6':size(g),'individual_z1_sum':baseline,'context_exact_expand_mean_ns':elapsed})
print(json.dumps({'method':'actual verified normalized declared receipts','cohorts':results,'all_task_sha':sha(wire(rows))},indent=1))
(d/'normalized-rows.json').write_text(json.dumps(rows,indent=1)+'\n')
(d/'factored-context.json').write_text(json.dumps(group(rows),indent=1)+'\n')
