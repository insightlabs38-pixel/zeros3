import pathlib,sys,json,hashlib,random,subprocess,lzma
base=pathlib.Path(sys.argv[1]);d=base/'zs-bcj-cross3618';out=d/'native3627';out.mkdir(exist_ok=True)
old=json.load(open('studies/3620/out/result.json'));rows=[]
for x in old:
 arch=x['arch'];name=x['name'];start=x['start']
 if x['kind']=='actual cross-built':p=d/('gofmt-'+name+'-'+arch+'.xz');blob=p.read_bytes()
 elif x['kind']=='actual selected code':p=d/'stream3619'/(arch+'-'+str(start)+'.xz');blob=p.read_bytes()
 else:
  raw=random.Random(3620+start).randbytes(131072);flag='riscv'if arch=='riscv64'else arch
  blob=subprocess.check_output(['xz','-6','--threads=1','--check=crc32','--'+flag+'=start='+str(start),'--lzma2=dict=65536','-c'],input=raw)
 assert hashlib.sha256(blob).hexdigest()==x['wire_sha'],name
 raw=lzma.decompress(blob);assert hashlib.sha256(raw).hexdigest()==x['raw_sha']
 # Actual first block filter IDs and property widths, VLI fields from header.
 h=blob[12:12+4*(blob[12]+1)];at=2
 def vli():
  global at
  n=0;s=0
  while True:
   b=h[at];at+=1;n|=(b&127)<<s
   if b<128:return n
   s+=7
 if h[1]&64:vli()
 if h[1]&128:vli()
 f=vli();pl=vli();prop=h[at:at+pl];assert f==(10 if arch=='arm64'else 11)
 assert pl in (0,4)and int.from_bytes(prop,'little')==start
 p=out/(name+'.xz');p.write_bytes(blob)
 rows.append(dict(name=name,arch=arch,kind=x['kind'],start=start,size=len(raw),wire=len(blob),wire_sha=x['wire_sha'],raw_sha=x['raw_sha'],filter=f,props=pl,path=str(p)))
# Earlier no-BCJ controls, same external producer and exact size.
for arch in ('arm64','riscv64'):
 for tag in ('whole','text'):
  p=d/(f'gofmt-{arch}-{tag}-none.xz');b=p.read_bytes();raw=lzma.decompress(b)
  rows.append(dict(name=f'{arch}-{tag}-none',kind='actual unfiltered',arch=arch,start=0,size=len(raw),wire=len(b),wire_sha=hashlib.sha256(b).hexdigest(),raw_sha=hashlib.sha256(raw).hexdigest(),filter=33,props=1,path=str(p)))
print(json.dumps(rows,indent=2))
