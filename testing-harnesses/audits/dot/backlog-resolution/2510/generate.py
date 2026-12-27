import pathlib,struct,json,hashlib,blosc2
p=pathlib.Path(__file__).parent;src=p.parent/'2509';data=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2509');rec=json.loads((src/'results.json').read_text());sha=lambda b:hashlib.sha256(b).hexdigest()
result=[]
for r in rec['results'][1:]:
 n=r['name'];per=int(n[5:])
 for suffix,rr in (('',r['original']),('-changed',r['updated'])):
  path=data/(n+suffix+'.b2');f=path.read_bytes();assert sha(f)==rr['frameSHA']
  a=blosc2.open(str(path),mode='r');h=struct.unpack_from('>I',f,11)[0];end=h+struct.unpack_from('>Q',f,39)[0];ci=struct.unpack_from('<I',f,end+12)[0];idx=blosc2.decompress2(f[end:end+ci]);off=struct.unpack('<'+'Q'*(len(idx)//8),idx);chunks=[];blocks=[];queries=[]
  for j,o in enumerate(off):
   x=h+o;cb=struct.unpack_from('<I',f,x+12)[0];ch=f[x:x+cb];nb=struct.unpack_from('<I',ch,8)[0];starts=struct.unpack_from('<'+'I'*nb,ch,32);ss=sorted(starts);ends=dict(zip(ss,ss[1:]+[cb]));chunks.append(x+cb);blocks.extend([x+32+4*nb]+[x+ends[b] for b in ss])
   for row in rec['sample']:
    if row//128!=j:continue
    k=row%128//per;st=starts[k];q=a.schunk.get_vlblock(j,k);assert len(q)==struct.unpack_from('<I',ch,st)[0]
    queries.append(dict(row=row,chunk=j,block=k,header=[x,x+32+4*nb],payload=[x+st,x+ends[st]],full=[x,x+cb],plain=len(q),sha=sha(q)))
  result.append(dict(name=n+suffix,path=str(path),sha=sha(f),meta=[[0,h],[end,end+ci],[end+ci,len(f)]],components=sorted({h,*chunks,len(f)}),blocks=sorted({h,*blocks,end,len(f)}),queries=queries))
(p/'fixtures.json').write_text(json.dumps(result,separators=(',',':'))+'\n');print([(r['name'],len(r['components']),len(r['blocks']),len(r['queries'])) for r in result])
