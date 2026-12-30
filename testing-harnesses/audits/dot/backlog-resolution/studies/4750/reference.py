import pathlib,sys,struct,json,hashlib,collections,duckdb
sha=lambda b:hashlib.sha256(b).hexdigest();align=lambda n:(n+7)//8*8
root=pathlib.Path(sys.argv[1]);simple=pathlib.Path(sys.argv[2]);src=json.load(open('studies/4717/out/source.json'))['rows'];m=json.load(open('studies/4747/out/reference.json'));cats=json.load(open('studies/4743/out/reference.json'));out=[]
def flatten(q,t,path=[]):
 yield from ((path,i,s,t) for i,s in enumerate(q['segments']))
 for j,x in enumerate(q['children']):
  child={'id':53} if j==0 else t.get('child') if t['id']==101 else t.get('children')[j-1]['type'];yield from flatten(x,child,path+[j])
def extent(p,s,t):
 n=s['count'];codec=s['codec'];tid=t['id'];w={10:1,11:1,12:2,13:4,14:8,22:4,23:8,28:1,29:2,30:4,31:8,50:16}.get(tid)
 if codec==6:return struct.unpack_from('<Q',p)[0]
 if codec in (10,11):return struct.unpack_from('<I',p)[0]
 if codec==15:
  ds,dc,mode,lw,iw,ss=struct.unpack_from('<IIBBBxI',p);assert dc and mode in (0,1,2) and lw<=32 and iw<=32;return align(align(align(16+ds)+ss)+((dc+31)//32)*4*lw)+((n+31)//32)*4*iw
 if codec==3:
  assert w;co=struct.unpack_from('<Q',p)[0];assert co>=8 and co<=len(p) and co%8==0;pos=i=0
  while pos<n:
   assert 8+(i+1)*w<=co and co+(i+1)*2<=len(p);v=struct.unpack_from('<H',p,co+2*i)[0];assert v<=n-pos;pos+=v;i+=1
  return co+2*i
 if codec==1 and tid==53:return ((n+63)//64)*8
 raise ValueError((codec,tid))
for i,(r,c) in enumerate(zip(m,cats)):
 if i<len(src):a=src[i];assert a['profile']==r['profile'];z=(root/a['file']).read_bytes();path=root/a['file'];bs=a['blockSize']
 else:path=simple/r['profile'];z=path.read_bytes();a=json.load(open('studies/4724/out/source.json' if r['profile']=='strings.duckdb' else 'studies/4734/out/source.json'));bs=a['blockSize']
 assert sha(z)==a['sourceSHA'];rows=[];controls=0;validity=0;conn=duckdb.connect(str(path),read_only=True)
 for t in r['tables']:
  typ=next(e for e in c['entries'] if e['kind']==1 and e['name']==t['table']);
  for column in t['columns']:
   typcol=typ['columns'][column['column']]
   for ch,j,s,kind in flatten(column['receipt'],typcol['typeTree']):
    if s['block']<0:continue
    at=12288+s['block']*bs+8+s['offset'];p=z[at:12288+(s['block']+1)*bs];n=extent(p,s,kind);assert 0<n<=len(p)
    if s['hasByteSize']:assert n==s['byteSize'],(r['profile'],t['table'],ch,s,n);controls+=1
    if s['codec']==1 and kind['id']==53 and ch==[0]:
     start=column['rowGroup']*a['rowGroup']+s['start'];col=typcol['name'];q=conn.execute('select rowid,"'+col+'" is not null from "'+t['table']+'" where rowid>=? and rowid<?',[start,start+s['count']]).fetchall()
     for rowid,valid in q:
      k=rowid-start;assert bool((p[k//8]>>(k%8))&1)==valid;validity+=1
    rows.append(dict(table=t['table'],rowGroup=column['rowGroup'],column=column['column'],path=ch,segment=j,codec=s['codec'],count=s['count'],block=s['block'],offset=s['offset'],legacy=not s['hasByteSize'],bytes=n,sha=sha(p[:n])))
 conn.close();out.append(dict(profile=r['profile'],rows=rows,explicitControls=controls,visibleValidity=validity))
print(json.dumps(out,separators=(',',':')))
