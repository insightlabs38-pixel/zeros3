import sys,json,hashlib,zlib,random
raw=json.load(open(sys.argv[1]));v=[x for x in raw if not x.get('unavailable')]
assert len(v)>64
names={};members=0
for i,x in enumerate(v):
 seen=set()
 for row in x['result']['Rows']:
  h,n=row['SHA'],row['Length'];assert h not in seen;seen.add(h);members+=1
  mask,l=names.get(h,(0,n));assert n==l;names[h]=(mask|1<<i,n)
order=sorted(names);masks=sorted({m for m,n in names.values()});idx={m:i for i,m in enumerate(masks)}
width=max(1,(len(masks)-1).bit_length());rb=(len(v)+7)//8
table=b''.join(m.to_bytes(rb,'little') for m in masks)
code=bytearray((len(order)*width+7)//8)
for i,h in enumerate(order):
 k=idx[names[h][0]]
 for j in range(width):
  if k>>j&1:pos=i*width+j;code[pos//8]|=1<<(pos%8)
decoded=[int.from_bytes(table[i:i+rb],'little') for i in range(0,len(table),rb)]
assert decoded==masks
ids=[]
for i,h in enumerate(order):
 k=sum(((code[(i*width+j)//8]>>((i*width+j)%8))&1)<<j for j in range(width))
 assert decoded[k]==names[h][0];ids.append(k)
rootbits=[]
for i in range(len(v)):
 b=bytearray((len(order)+7)//8)
 for j,h in enumerate(order):
  if names[h][0]>>i&1:b[j//8]|=1<<(j%8)
 rootbits.append(bytes(b))
# Real prefix and same-series histories plus deterministic sampled arbitrary masks, not exhaustive at 70+ roots.
q={0,(1<<len(v))-1}
for i,x in enumerate(v):
 q.add(1<<i);q.add((1<<i)-1)
 s=x['version'].rsplit('.',1)[0]
 q.add(sum(1<<j for j,y in enumerate(v) if j<i and y['version'].rsplit('.',1)[0]==s))
rng=random.Random(3990)
for _ in range(2048):q.add(rng.getrandbits(len(v)))
digest=hashlib.sha256();checks=0
for mask in sorted(q):
 bits=bytes([int(bool(m&mask)) for m in decoded])
 row=bytearray((len(order)+7)//8)
 for i,h in enumerate(order):
  b=bits[ids[i]]
  assert bool(b)==bool(names[h][0]&mask)
  if b:row[i//8]|=1<<(i%8)
  checks+=1
 digest.update(row)
# Compact durable artifact/source/digest receipts; raw membership data can be regenerated exactly.
receipts=[{k:x[k] for k in x if k!='result'}|{'sourceManifest':x['result']['Manifest'],'files':x['result']['Files'],'logical':x['result']['Logical'],'references':x['result']['References'],'named':len(x['result']['Rows']),'namedSHA':hashlib.sha256(json.dumps(x['result']['Rows'],sort_keys=True,separators=(',',':')).encode()).hexdigest()} for x in v]
out={'roots':len(v),'unavailable':[x for x in raw if x.get('unavailable')],'names':len(order),'memberships':members,'classes':len(masks),'width':width,'dictionary':36*len(order),'directLists':36*members,'maskBytesPerRootSet':rb,'classTable':len(table),'codes':len(code),'codeZlib':len(zlib.compress(code)),'rawMasks':len(order)*rb,'rawRootBitmaps':sum(map(len,rootbits)),'rootBitmapZlib':sum(len(zlib.compress(b)) for b in rootbits),'queries':len(q),'exactComparisons':checks,'unionSHA':digest.hexdigest(),'receipts':receipts}
print(json.dumps(out,sort_keys=True,separators=(',',':')))
