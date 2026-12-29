import json,sys,collections,zlib,hashlib
raw=json.load(open(sys.argv[1]));vs=[x for x in raw if not x.get('unavailable')];n=len(vs);names={}
for i,x in enumerate(vs):
 for row in x['result']['Rows']:
  h,l=row['SHA'],row['Length'];m,p=names.get(h,(0,l));assert p==l;names[h]=(m|1<<i,l)
freq=collections.Counter(m for m,l in names.values());classes=sorted(freq);rb=(n+7)//8;arms=[]
for block in (1,4,8,16,32,64,128,len(classes)):
 records=[];offs=[0]
 for start in range(0,len(classes),block):
  plain=b''.join(m.to_bytes(rb,'little')for m in classes[start:start+block])
  z=zlib.compress(plain)
  b=min((b'\0'+plain,b'\1'+z),key=len);records.append(b);offs.append(offs[-1]+len(b))
 width=max(1,(offs[-1].bit_length()+7)//8);idx=b''.join(o.to_bytes(width,'little')for o in offs);payload=b''.join(records)
 totalwork=0;digest=hashlib.sha256();cache={}
 for i,m in enumerate(classes):
  j=i//block;a=int.from_bytes(idx[j*width:(j+1)*width],'little');b=int.from_bytes(idx[(j+1)*width:(j+2)*width],'little')
  data=payload[a:b];plain=data[1:] if data[0]==0 else zlib.decompress(data[1:]);assert len(plain)==min(block,len(classes)-j*block)*rb
  off=i%block*rb;got=int.from_bytes(plain[off:off+rb],'little');assert got==m
  digest.update(got.to_bytes(rb,'little'));totalwork+=len(plain)*freq[m]
 arms.append({'block':block,'blocks':len(records),'payload':len(payload),'offsets':len(idx),'total':len(payload)+len(idx),'coldDecodedBytesWeighted':totalwork,'maxDecodedBytes':min(block,len(classes))*rb,'digest':digest.hexdigest()})
assert len({a['digest'] for a in arms})==1
print(json.dumps({'roots':n,'names':len(names),'classes':len(classes),'rawTable':len(classes)*rb,'arms':arms,'classMasks':[m.to_bytes(rb,'little').hex() for m in classes],'classFrequency':[freq[m] for m in classes]},sort_keys=True,separators=(',',':')))
