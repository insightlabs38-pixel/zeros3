"""The local verifier provides exact trusted binding and verified bytes, not a user-supplied certificate."""
import pathlib,sys,json
from admission import *
plan=json.load(open(sys.argv[1]));directory=pathlib.Path(sys.argv[2]);bindings=json.load(open(directory/'bindings.json'))
assert len(bindings)==len(plan['cases'])==25
preds={label:(lo,hi)for label,lo,hi in predicates}
receipts={};report=[]
for i,c in enumerate(plan['cases']):
 binding=bindings[i];key=(binding['Tree'],binding['Generation'],binding['Commitment'],c['file'],c['size'])
 pieces=[]
 for j,r in enumerate(c['ranges']):
  v=(directory/f'{i}-{j}.bin').read_bytes();assert len(v)==r['length'] and sha(v)==r['sha'];pieces.append((r['offset'],r['offset']+r['length'],v))
 guard=Guard(parts=pieces)
 if c['kind']=='admission':
  vals=admission(guard,c['size'],4);digest=sha(json.dumps(vals,sort_keys=True,separators=(',',':')).encode())
  assert digest==c['value_sha'];receipts[key]=digest
 elif c['kind']=='different-root':
  assert key not in receipts and any(k[-2:]==key[-2:]for k in receipts)
  report.append(dict(case=i,kind=c['kind'],rejected=True));continue
 else:
  assert key in receipts
  rows,*_=query(guard,c['size'],4,*preds[c['label']]);digest=sha(json.dumps(rows,separators=(',',':')).encode());assert digest==c['value_sha']
 report.append(dict(case=i,kind=c['kind'],file=c['file'],value_sha=digest,selected=sum(y-x for x,y,_ in pieces)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
