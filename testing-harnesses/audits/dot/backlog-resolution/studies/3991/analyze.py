import json,sys,collections,zlib,random,hashlib,struct
raw=json.load(open(sys.argv[1]));versions=[x for x in raw if not x.get('unavailable')]
assert len(versions)>64
byname={}
for i,x in enumerate(versions):
 for row in x['result']['Rows']:
  h,n=row['SHA'],row['Length'];m,old=byname.get(h,(0,n));assert old==n
  byname[h]=(m|1<<i,n)
order=sorted(byname);masks=[byname[h][0] for h in order];freq=collections.Counter(masks);rb=(len(versions)+7)//8
def pack(codes,width):
 out=bytearray((len(codes)*width+7)//8)
 for i,v in enumerate(codes):
  for j in range(width):
   if v>>j&1:k=i*width+j;out[k//8]|=1<<(k%8)
 return bytes(out)
def unpack(data,i,width):
 return sum(((data[(i*width+j)//8]>>((i*width+j)%8))&1)<<j for j in range(width))
res=[]
for threshold in (1,2,3,4,8,16):
 classes=sorted(m for m,n in freq.items() if n>=threshold);ix={m:i for i,m in enumerate(classes)};width=max(1,(len(classes)-1).bit_length())
 table=b''.join(m.to_bytes(rb,'little') for m in classes)
 flags=bytearray((len(masks)+7)//8);esc=[];codes=[];rank=[]
 for i,m in enumerate(masks):
  if i%64==0:rank.append(len(esc))
  if m in ix:codes.append(ix[m])
  else:flags[i//8]|=1<<(i%8);esc.append(m)
 code=pack(codes,width);direct=b''.join(m.to_bytes(rb,'little') for m in esc)
 ranks=b''.join(struct.pack('<I',n) for n in rank)
 def get(i):
  if not esc:
   c=unpack(code,i,width);return int.from_bytes(table[c*rb:(c+1)*rb],'little')
  start=(i//64)*64
  r=struct.unpack_from('<I',ranks,(i//64)*4)[0]
  r+=sum((flags[j//8]>>(j%8))&1 for j in range(start,i))
  if flags[i//8]>>(i%8)&1:return int.from_bytes(direct[r*rb:(r+1)*rb],'little')
  c=unpack(code,i-r,width);return int.from_bytes(table[c*rb:(c+1)*rb],'little')
 # All positions random order; no use of the original classes in encoded reads.
 perm=list(range(len(masks)));random.Random(3991).shuffle(perm)
 for i in perm:assert get(i)==masks[i]
 # All-table arm needs no escape metadata at all; charge only payload in this case.
 flagbytes=len(flags) if esc else 0;rankbytes=len(ranks) if esc else 0
 total=len(table)+len(code)+len(direct)+flagbytes+rankbytes
 seq=len(table)+len(code)+len(direct)+flagbytes
 # Stable exact reconstruction witness in sorted digest order for every arm.
 h=hashlib.sha256()
 for i in range(len(masks)):h.update(get(i).to_bytes(rb,'little'))
 res.append({'threshold':threshold,'classes':len(classes),'width':width,'escaping':len(esc),'table':len(table),'codes':len(code),'direct':len(direct),'flags':flagbytes,'ranks':rankbytes,'lookupBytes':total,'sequentialBytes':seq,'exact':len(masks),'maskSHA':h.hexdigest()})
assert len({x['maskSHA'] for x in res})==1
print(json.dumps({'roots':len(versions),'names':len(masks),'classes':len(freq),'rootMaskBytes':rb,'arms':res},sort_keys=True,separators=(',',':')))
