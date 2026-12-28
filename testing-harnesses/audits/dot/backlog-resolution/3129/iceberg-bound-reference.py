import json,struct,math
source=json.load(open('studies/3123/out/result.json'))
def bounds(x,lower):
 suffix='min' if lower else 'max';a=[x[k+suffix] for k in 'xyzm']
 if a[0] is None or a[1] is None:return None
 if a[3] is not None:
  if a[2] is None:a[2]=float('nan')
 elif a[2] is not None:a=a[:3]
 else:a=a[:2]
 return struct.pack('<'+'d'*len(a),*a)
def decode(b):
 if b is None:return None
 assert len(b) in [16,24,32];a=list(struct.unpack('<'+'d'*(len(b)//8),b))
 return [None if math.isnan(x) else x for x in a]+[None]*(4-len(a))
rows=[]
for x in source:
 lo,hi=bounds(x['bounds'],True),bounds(x['bounds'],False);a,b=decode(lo),decode(hi)
 if a is not None:
  assert a==[x['bounds'][k+'min'] for k in 'xyzm'] and b==[x['bounds'][k+'max'] for k in 'xyzm']
 rows.append(dict(group=x['group'],lower_hex=None if lo is None else lo.hex(),upper_hex=None if hi is None else hi.hex(),bytes=0 if lo is None else len(lo)+len(hi),dimensions=0 if a is None else sum(v is not None for v in a)))
print(json.dumps(rows,indent=2))
