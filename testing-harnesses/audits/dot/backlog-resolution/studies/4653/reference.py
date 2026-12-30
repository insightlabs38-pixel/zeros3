"""Original incremental stream dependency and independently complete file projection."""
import pathlib,sys,json,hashlib,struct
z=pathlib.Path(sys.argv[1]).read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4651/out/result.json'));assert sha(z)==m['sourceSHA']
def attrs(c):
 out={}
 for a in c['attrs']:
  v=z[a['offset']:a['offset']+a['bytes']];assert sha(v)==a['sha'];out[a['type']]=v
 return out
def num(b):return struct.unpack('<Q',b)[0]
def identity(a,u,t):return a[u].hex(),num(a[t])
members=[];rootIds={identity(attrs(s['commands'][0]),1,2) for s in m['streams']}
for s in m['streams']:
 a=attrs(s['commands'][0]);root=identity(a,1,2);parent=identity(a,20,21);assert parent not in rootIds;files={};deletes=[]
 for c in s['commands'][1:]:
  a=attrs(c);typ=c['type'];path=a.get(15,b'').decode()
  if typ==3:assert path not in files;files[path]=dict(bytes=bytearray(),unknown=[],commands=[],size=0)
  elif typ==9:
   to=a[16].decode();assert path in files and to not in files;files[to]=files.pop(path)
  elif typ==11:
   if path in files:del files[path]
   else:deletes.append(path)
  elif typ==15:
   assert path in files;f=files[path];at=num(a[18]);data=a[19];end=at+len(data);assert end<=8<<20
   if end>len(f['bytes']):f['bytes'].extend(bytes(end-len(f['bytes'])))
   f['bytes'][at:end]=data;f['size']=max(f['size'],end);f['commands'].append(dict(offset=c['offset'],commandSHA=c['sha'],logical=at,bytes=len(data),dataSHA=sha(data)));assert not f['unknown']
  elif typ==16:
   assert path in files;f=files[path];at,n=num(a[18]),num(a[24]);cl=identity(a,20,21);assert cl not in rootIds;f['unknown'].append(dict(root=cl,path=a[22].decode(),sourceOffset=num(a[23]),logical=at,bytes=n));f['size']=max(f['size'],at+n)
  elif typ==17:
   assert path in files;f=files[path];n=num(a[4]);assert n<=8<<20
   if not f['unknown']:
    if n>len(f['bytes']):f['bytes'].extend(bytes(n-len(f['bytes'])))
    else:del f['bytes'][n:]
   else:assert n==f['size']
   f['size']=n
  elif typ in (18,19,20,21):pass
  else:raise ValueError(typ)
 values=[]
 for path,f in sorted(files.items()):
  if f['unknown']:values.append(dict(path=path,size=f['size'],kind='requires-external-clone',unknown=f['unknown']));continue
  assert len(f['bytes'])==f['size'];ranges=sorted((r['logical'],r['logical']+r['bytes']) for r in f['commands']);at=0
  for lo,hi in ranges:assert lo==at;at=hi
  assert at==f['size'];values.append(dict(path=path,size=f['size'],kind='exact-new-file',sha=sha(f['bytes']),commands=f['commands']))
 members.append(dict(root=root,parent=parent,requiresParent=True,inheritedDeletes=deletes,files=values))
print(json.dumps(dict(sourceSHA=m['sourceSHA'],completeRootCount=0,streams=members),separators=(',',':')))
