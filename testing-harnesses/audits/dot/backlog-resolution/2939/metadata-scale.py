import pathlib,sys,shutil,hashlib,tiledb,numpy as np,struct,zlib,json,bisect
src=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);weather=np.load(sys.argv[3])
cfg={'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2};ctx=tiledb.Ctx(tiledb.Config(cfg))
shutil.copytree(src,dest)
width={0:4,1:8,2:4,3:8,4:1,5:1,6:1,7:2,8:2,9:4,10:8,11:1,12:1,13:2,14:4,15:2,16:4,40:1,41:1}
for ts,scenario in ((6000,'small'),(7000,'large'),(8000,'mixed')):
 with tiledb.open(str(dest),'w',timestamp=ts,ctx=ctx) as a:
  if scenario!='large':
   for i in range(1024):a.meta[f'{scenario}-key-{i:04d}']=f'weather-row-{i%835:04d}'
  if scenario!='small':
   for i in range(6):a.meta[f'{scenario}-map-{i:02d}']=np.roll(weather,i*7,axis=0)
def sha(b):return hashlib.sha256(b).hexdigest()
def analyze(f):
 b=f.read_bytes();v,persist,logical,dt,cell,enc,ps=struct.unpack_from('<IQQB QB I',b);assert v==22 and enc==0 and ps==18
 count=struct.unpack_from('<Q',b,34+ps)[0];pos=42+ps;off=0;entries=[]
 for i in range(count):
  n,w,m=struct.unpack_from('<III',b,pos);pos+=12
  entries.append((off,n,pos,m,w));off+=n;pos+=m+w
 assert pos==len(b) and off==logical
 touched={};ends=[x[0]+x[1] for x in entries]
 def read(off,n):
  out=b''
  while n:
   i=bisect.bisect_right(ends,off);base,orig,p,m,w=entries[i]
   if i not in touched:
    meta=b[p:p+m];data=b[p+m:p+m+w];nm,nd=struct.unpack_from('<II',meta)
    assert nm==0 and nd==1
    decoded=zlib.decompress(data);assert len(decoded)==orig
    touched[i]=decoded
   part=touched[i][off-base:off-base+n];assert part;out+=part;off+=len(part);n-=len(part)
  return out
 rows=[];pos=0
 while pos<logical:
  size=struct.unpack('<I',read(pos,4))[0];pos+=4;key=read(pos,size).decode();pos+=size;deleted=read(pos,1)[0];pos+=1
  if deleted:rows.append((key,True));continue
  dtype,n=struct.unpack('<BI',read(pos,5));pos+=5;size=width[dtype]*n
  rows.append((key,False,dtype,n,pos,size));pos+=size
 assert pos==logical
 header_reads=len(touched);header_decoded=sum(entries[i][1] for i in touched);header_wire=sum(entries[i][3]+entries[i][4] for i in touched)+42+ps+12*len(entries)
 # independently reopen whole producer metadata, full parse all values and verify selected record.
 selected={}
 for row in rows:
  if len(row)>2 and row[0].startswith(('small-key-','mixed-key-','__np_flat_large-map-','__np_flat_mixed-map-')):
   key,_,dtype,n,p,size=row;selected[key]=sha(read(p,size))
 return dict(file=f.name,wire=len(b),logical=logical,chunks=count,rows=len(rows),index_chunks=header_reads,index_decoded=header_decoded,index_wire=header_wire,selected_count=len(selected),selection_sha=sha(json.dumps(selected,sort_keys=True).encode()))
print(json.dumps([analyze(f) for f in sorted((dest/'__meta').iterdir()) if f.is_file()],indent=2))
