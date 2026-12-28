import pathlib,sys,json,struct,zlib,hashlib,collections
root=pathlib.Path(sys.argv[1]);oracle=json.load(open('studies/3055/out/result.json'));width={0:4,1:8,2:4,3:8,4:1,5:1,6:1,7:2,8:2,9:4,10:8,11:1,12:1,13:2,14:4,15:2,16:4,40:1,41:1}
def sha(b):return hashlib.sha256(b).hexdigest()
def parse(b):
 v,w,n,dt,cell,enc,ps=struct.unpack_from('<IQQBQB I',b);assert v==22 and enc==0 and ps==18 and len(b)==34+ps+w;cnt=struct.unpack_from('<Q',b,34+ps)[0];pos=42+ps;frames=[];body=b'';pieces=[b[:pos]]
 for i in range(cnt):
  start=pos;orig,wire,meta=struct.unpack_from('<III',b,pos);pos+=12;m=b[pos:pos+meta];pos+=meta;pieces.append(b[start:pos]);d=b[pos:pos+wire];pos+=wire;nm,nd=struct.unpack_from('<II',m);assert nm==0 and len(m)==8+8*nd;off=0;dec=b''
  for j in range(nd):
   a,c=struct.unpack_from('<II',m,8+j*8);z=d[off:off+c];raw=zlib.decompress(z);assert len(raw)==a;frames.append(z);pieces.append(z);off+=c;dec+=raw
  assert off==len(d) and len(dec)==orig;body+=dec
 assert pos==len(b) and len(body)==n and b''.join(pieces)==b
 return frames,pieces,body

def physical_records(b):
 pos=0;out={}
 while pos<len(b):
  n=struct.unpack_from('<I',b,pos)[0];pos+=4;k=b[pos:pos+n].decode();pos+=n;dead=b[pos];pos+=1
  if dead:continue
  typ,count=struct.unpack_from('<BI',b,pos);pos+=5;size=width[typ]*count;v=b[pos:pos+size];pos+=size;out[k]=v
 return out

def dedup_size(parts):return sum(len(x) for x in {sha(x):x for x in parts}.values())
allframes=[];allpieces=[];allraw=[];rows=[];prev=None;seen=set();wire=0
for i,r in enumerate(oracle):
 b=(root/'__meta'/r['file']).read_bytes();assert sha(b)==r['wire_sha'];frames,pieces,logical=parse(b);records=physical_records(logical);k='__np_flat_'+r['key'];assert sha(records[k])==r['value_sha'];assert struct.unpack('<i',records['generation'])[0]==i;frame_ids=[sha(x) for x in frames];new=sum(len(x) for x in frames if sha(x) not in seen);seen.update(frame_ids);wire+=len(b)
 rows.append(dict(timestamp=r['timestamp'],file=r['file'],wire=len(b),frames=len(frames),new_frame_bytes=new,same_ordinal_adjacent=sum(a==z for a,z in zip(frame_ids,prev)) if prev else None,frame_ids=frame_ids,frame_bytes=list(map(len,frames))));prev=frame_ids;allframes+=frames;allpieces+=pieces;allraw.append(b)
 fixed=[p[i:i+65536] for p in allraw for i in range(0,len(p),65536)];
result=dict(rows=rows,raw_wire=wire,unique_whole=dedup_size(allraw),unique_fixed64k=dedup_size(fixed),unique_frames=dedup_size(allframes),unique_all_natural_pieces=dedup_size(allpieces),natural_piece_count=len(allpieces),unique_natural_count=len({sha(p) for p in allpieces}))
print(json.dumps(result,indent=2))
