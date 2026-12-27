import json,hashlib,pathlib,struct,random,collections
import blosc2
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2nd2508');d.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();frames=[]
for x in json.loads((p.parent/'2495/fixtures.json').read_text()):
 if x['name'] in ('map-old','map-new','point-old','point-new','full-zeros','asarray-zeros','full-repeated','full-nan'):frames.append((x['name'],pathlib.Path(x['path']),x['sha']))
for x in json.loads((p.parent/'2496/data/manifest.json').read_text()):frames.append((x['file'],p.parent/'2496/data'/x['file'],x['sha']))
for x in json.loads((p.parent/'2504/data/manifest.json').read_text()):frames.append((x['name'],p.parent/'2504/data'/x['file'],x['sha']))
for x in json.loads((p.parent/'2506/fresh-holdouts.json').read_text()):frames.append((x['name'],pathlib.Path(x['old']),x['oldsha']))
rows=[];packet=bytearray();stats=collections.Counter();negative=collections.Counter();seen=set()
for name,path,want in frames:
 frame=path.read_bytes();assert sha(frame)==want;x=blosc2.open(str(path),mode='r');h=struct.unpack_from('>I',frame,11)[0];data=struct.unpack_from('>Q',frame,39)[0];end=h+data;c=struct.unpack_from('<I',frame,end+12)[0];idx=blosc2.decompress2(frame[end:end+c]);offs=struct.unpack('<'+'Q'*(len(idx)//8),idx);assert len(offs)==x.schunk.nchunks
 rng=random.Random(2508);sample={0,len(offs)-1,len(offs)//2,*rng.sample(range(len(offs)),min(8,len(offs)))};count=0
 for j in sorted(sample):
  off=offs[j];virtual=off>>63!=0
  if virtual:chunk=x.schunk.get_chunk(j)
  else:o=h+off;n=struct.unpack_from('<I',frame,o+12)[0];chunk=frame[o:o+n];assert chunk==x.schunk.get_chunk(j)
  head=chunk[:32];n,bs,cb=struct.unpack_from('<III',head,4);assert cb==len(chunk) and bs>0 and n>0;plain=blosc2.decompress2(chunk);assert len(plain)==n;nb=(n+bs-1)//bs;sp=(head[31]>>4)&7;allblocks=[]
  if not sp and not head[2]&2:
   offsets=struct.unpack_from('<'+'I'*nb,chunk,32);sort=sorted(offsets);ends={a:b for a,b in zip(sort,sort[1:]+[len(chunk)])}
  else:offsets=None;ends=None
  for k in range(nb):
   want=plain[k*bs:min(n,(k+1)*bs)];payload=chunk[32:] if sp else chunk[32+k*bs:32+k*bs+len(want)] if head[2]&2 else chunk[offsets[k]:ends[offsets[k]]];stream=[]
   if not sp and not head[2]&2:
    at=0
    while at<len(payload):
     assert len(payload)-at>=4;z=struct.unpack_from('<i',payload,at)[0];at+=4
     if z<0:token=payload[at];at+=1;negative[(z,token)]+=1;stream.append('repeat')
     elif z==0:stream.append('zero')
     else:assert z<=len(payload)-at;stream.append('positive');at+=z
    assert at==len(payload)
   key=(head[2]>>5,head[3],head[16:22].hex(),head[2]&16,sp,len(stream),tuple(sorted(set(stream))),len(want)%8,virtual);stats[key]+=1
   # Fixed stratified sample plus first observed representation/stream geometry.
   if k not in (0,nb//2,nb-1) and key in seen:continue
   seen.add(key);o=len(packet);packet.extend(payload);rows.append(dict(frame=name,chunk=j,block=k,header=head.hex(),payloadOffset=o,payloadBytes=len(payload),plainBytes=len(want),sha=sha(want),virtual=virtual,streams=len(stream),special=sp,codec=head[2]>>5));count+=1
 print(name,'actual samples',count,'physical logical chunks',len(offs))
# Actual producer controlled block stream zero and repeated byte cases. No invented compressed record.
source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();body=bytes(4096)+bytes([17])*4096+source[:4096]+bytes([255])*4096
for ts in (1,2,4):
 chunk=blosc2.compress2(body,cparams=blosc2.CParams(codec=blosc2.Codec.ZSTD,clevel=3,typesize=ts,blocksize=4096,nthreads=1,filters=[blosc2.Filter.NOFILTER]*6));assert blosc2.decompress2(chunk)==body;head=chunk[:32];n,bs,cb=struct.unpack_from('<III',head,4);assert n==len(body) and bs==4096 and cb==len(chunk);off=struct.unpack_from('<IIII',chunk,32);ends=off[1:]+(len(chunk),)
 for k,(a,b) in enumerate(zip(off,ends)):
  payload=chunk[a:b];z=struct.unpack_from('<i',payload)[0];
  if z<0:negative[(z,payload[4])]+=1
  o=len(packet);packet.extend(payload);rows.append(dict(frame='controlled-runlen-ts'+str(ts),chunk=0,block=k,header=head.hex(),payloadOffset=o,payloadBytes=len(payload),plainBytes=bs,sha=sha(body[k*bs:(k+1)*bs]),virtual=False,streams=1,special=0,codec=head[2]>>5))
(d/'payload.bin').write_bytes(packet);(p/'fixtures.json').write_text(json.dumps(dict(payload=str(d/'payload.bin'),payloadSHA=sha(packet),rows=rows),separators=(',',':'))+'\n');(p/'geometry.json').write_text(json.dumps({'types':[[str(k),v] for k,v in stats.items()],'negative':[[list(k),v] for k,v in negative.items()]},indent=2)+'\n');print('total',len(rows),'bytes',len(packet),'observed negative',negative.most_common(12))
