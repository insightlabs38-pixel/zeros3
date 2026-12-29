import pathlib,sys,json,hashlib,difflib,struct,random
from reference import encode,decode,MAX
base=pathlib.Path(sys.argv[1]);out=base/(sys.argv[2] if len(sys.argv)>2 else 'zs-mumbling3751');out.mkdir(exist_ok=True)
manifest=json.load(open('/tmp/zs-resume/studies/3744/out/manifest.json'))['documents']
source={d['path']:d for d in manifest if d['release'].startswith('go1.26.0')}
newer={d['path']:d for d in manifest if d['release'].startswith('go1.27.0')}
r0=base/'zs-go126-3572/go/src';r1=base/'zs-dot.xdz0Ui/toolchain/go/src'
def sha(x):return hashlib.sha256(x).hexdigest()
def add(name,positions,limit,kind):
 p=sorted(set(positions));assert not p or p[-1]<limit<=MAX
 root=out/name;root.mkdir(exist_ok=True)
 raw=struct.pack('<%dI'%len(p),*p);wire=encode(p);assert decode(wire)==p
 (root/'positions.bin').write_bytes(raw);(root/'reference.bin').write_bytes(wire);(root/'limit.txt').write_text(str(limit)+'\n')
 spans=0;last=-2
 for x in p:
  if x!=last+1:spans+=1
  last=x
 rows.append(dict(name=name,kind=kind,limit=limit,cardinality=len(p),position_sha=sha(raw),reference_sha=sha(wire),reference_bytes=len(wire),plain_bitmap=(limit+7)//8,plain_u32=len(raw),span_pairs=spans*8))
rows=[];paths=sorted(source);line_offset=0;positions={'deleted':[],'replaced':[]};file_deleted=[];file_replaced=[];shards={i:[0,[],[]]for i in range(8)}
for i,p in enumerate(paths):
 a=(r0/p).read_bytes();b=(r1/p).read_bytes()
 assert sha(a)==source[p]['sha256'] and sha(b)==newer[p]['sha256']
 x=a.splitlines(keepends=True);y=b.splitlines(keepends=True)
 sh=int(source[p]['release'].rsplit('shard',1)[1]);st=shards[sh];off=st[0]
 if a!=b:
  file_replaced.append(i)
  for op,start,end,_,_ in difflib.SequenceMatcher(None,x,y,autojunk=False).get_opcodes():
   if op in ('delete','replace'):
    k=0 if op=='delete' else 1;positions['deleted' if k==0 else 'replaced'].extend(range(line_offset+start,line_offset+end));st[k+1].extend(range(off+start,off+end))
 line_offset+=len(x);st[0]+=len(x)
assert not set(positions['deleted'])&set(positions['replaced'])
add('actual-file-replaced',file_replaced,len(paths),'actual Go file-position proxy')
for role,ps in positions.items():add('actual-lines-'+role,ps,line_offset,'actual source-line-position proxy')
add('actual-lines-union',positions['deleted']+positions['replaced'],line_offset,'actual source-line-position proxy')
for i,(n,d,r) in shards.items():
 assert not set(d)&set(r)
 for name,p in [('deleted',d),('replaced',r),('union',d+r)]:add(f'actual-shard{i}-{name}',p,n,'actual source-line-position proxy')
# Bounded controls reflect format transitions, not actual workload.
add('empty',[],1,'control');add('max-sparse',[0,255,256,MAX-1],MAX,'control')
add('dense-boundary',list(range(31))+list(range(256,288))+list(range(512,545)),768,'control')
add('max-contiguous',list(range(MAX-65536,MAX)),MAX,'control')
rng=random.Random(13751);add('random-sparse',rng.sample(range(MAX),1000),MAX,'control')
(out/'cases.txt').write_text('\n'.join(x['name']for x in rows)+'\n')
print(json.dumps(rows,sort_keys=True,indent=2))
