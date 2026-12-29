import pathlib,sys,subprocess,hashlib,json,lzma,struct
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';outdir=d/'xz3559';outdir.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
r=json.load(open(pathlib.Path(__file__).parent.parent/'3550/out/result.json'));q=next(x for x in r['rows']if x['codec']=='xz')
sources=[]
for o in q['objects']:
 p=d/'binary-xz-a'/o['fields']['URL'];plain=d/('original.nar'if o['store']==r['source']else 'dependent-cache.nar');sources.append(('nix-source'if o['store']==r['source']else 'nix-dependent',p,plain))
for name,args in [('holdout-1block',['--check=crc64']),('holdout-4MiB',['--check=sha256','--block-size=4MiB'])]:
 plain=d/'holdout.nar';a=outdir/(name+'-a.xz');b=outdir/(name+'-b.xz')
 for p in (a,b):
  with p.open('wb')as f:subprocess.run(['xz','-6','--threads=1',*args,'-c',str(plain)],stdout=f,check=True)
 assert sha(a.read_bytes())==sha(b.read_bytes());sources.append((name,a,plain))
def vli(b,i):
 v=0
 for j in range(9):
  x=b[i];i+=1;v|=(x&127)<<(7*j)
  if x<128:assert j==0 or x!=0;return v,i
 raise AssertionError('vli')
rows=[]
for name,p,source in sources:
 wire=p.read_bytes();raw=source.read_bytes();assert lzma.decompress(wire)==raw
 lines=subprocess.check_output(['xz','--robot','--list','-vv',str(p)],text=True).splitlines();blocks=[]
 for line in lines:
  fields=line.split('\t')
  if fields[0]!='block':continue
  stream,block,num,off,rawOff,total,rawSize=map(int,fields[1:8]);hs=int(fields[11]);coded=int(fields[13]);assert stream==1 and fields[15].startswith('--lzma2=')
  header=wire[off:off+hs];flags=header[1];i=2
  if flags&0x40:_,i=vli(header,i)
  if flags&0x80:_,i=vli(header,i)
  filter,i=vli(header,i);plen,i=vli(header,i);assert filter==0x21 and plen==1;prop=header[i];dictionary=(2|prop&1)<<(prop//2+11)
  payload=wire[off+hs:off+hs+coded];assert payload[-1]==0 and len(payload)==coded
  expected=raw[rawOff:rawOff+rawSize];decoded=lzma.decompress(payload,format=lzma.FORMAT_RAW,filters=[dict(id=lzma.FILTER_LZMA2,dict_size=dictionary)]);assert decoded==expected
  at=0;chunks=[]
  while True:
   ctl=payload[at];at+=1
   if ctl==0:break
   if ctl in(1,2):length=int.from_bytes(payload[at:at+2],'big')+1;at+=2;codedSize=length;properties=None
   else:
    assert ctl>=128;length=((ctl&31)<<16|int.from_bytes(payload[at:at+2],'big'))+1;codedSize=int.from_bytes(payload[at+2:at+4],'big')+1;at+=4;properties=payload[at]if ctl>=192 else None
    if ctl>=192:at+=1
   chunks.append(dict(control=ctl,raw=length,coded=codedSize,properties=properties));at+=codedSize
  assert at==len(payload)and sum(x['raw']for x in chunks)==rawSize
  blocks.append(dict(offset=off,header=hs,coded=coded,raw_offset=rawOff,raw_size=rawSize,dictionary=dictionary,check=fields[9],raw_sha=sha(expected),chunks=chunks))
 rows.append(dict(name=name,path=str(p),wire=len(wire),wire_sha=sha(wire),raw=len(raw),raw_sha=sha(raw),blocks=blocks))
print(json.dumps(rows,indent=2))
