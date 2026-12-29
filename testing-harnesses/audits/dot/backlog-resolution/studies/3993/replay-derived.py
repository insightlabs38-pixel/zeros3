import json,sys,zlib,hashlib
x=json.load(open(sys.argv[1]));n=x['roots'];rb=(n+7)//8
classes=[int.from_bytes(bytes.fromhex(s),'little') for s in x['classMasks']];freq=x['classFrequency']
assert len(classes)==len(freq)==x['classes'] and sum(freq)==x['names'] and classes==sorted(set(classes)) and all(0<m<1<<n for m in classes)
for old in x['arms']:
 block=old['block'];records=[];offsets=[0]
 for i in range(0,len(classes),block):
  p=b''.join(m.to_bytes(rb,'little')for m in classes[i:i+block]);z=zlib.compress(p)
  record=min((b'\0'+p,b'\1'+z),key=len);records.append(record);offsets.append(offsets[-1]+len(record))
 width=max(1,(offsets[-1].bit_length()+7)//8);idx=b''.join(v.to_bytes(width,'little')for v in offsets);body=b''.join(records)
 total=0;digest=hashlib.sha256()
 for i,m in enumerate(classes):
  j=i//block;a=int.from_bytes(idx[j*width:(j+1)*width],'little');b=int.from_bytes(idx[(j+1)*width:(j+2)*width],'little')
  data=body[a:b];p=data[1:] if data[0]==0 else zlib.decompress(data[1:])
  off=i%block*rb;got=int.from_bytes(p[off:off+rb],'little');assert got==m
  total+=len(p)*freq[i];digest.update(got.to_bytes(rb,'little'))
 assert old['payload']==len(body) and old['offsets']==len(idx) and old['total']==len(body)+len(idx) and old['coldDecodedBytesWeighted']==total and old['digest']==digest.hexdigest()
print(json.dumps({'classes':len(classes),'roots':n,'arms':len(x['arms']),'classDigest':hashlib.sha256(b''.join(m.to_bytes(rb,'little')for m in classes)).hexdigest(),'exact':True},sort_keys=True))
