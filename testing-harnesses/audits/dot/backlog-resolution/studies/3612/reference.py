import pathlib,sys,subprocess,hashlib,struct,zlib,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-nar3543';out=d/'xz3612';out.mkdir(exist_ok=True)
r=json.load(open(pathlib.Path(__file__).parent.parent/'3559/out/result.json'));p={x['name']:pathlib.Path(x['path']) for x in r}
p['none']=d/'checked3576-none.xz';p['crc32']=d/'checked3576-crc32.xz';p['empty']=out/'empty.xz';p['empty'].write_bytes(subprocess.check_output(['xz','-c'],input=b''))
def vli(b,at):
 v=0
 for i in range(9):
  assert at<len(b);x=b[at];at+=1;v|=(x&127)<<(7*i)
  if x<128:assert i==0 or x!=0;return v,at
 raise AssertionError('VLI')
def stream_index(b):
 end=len(b);res=[]
 while end:
  pad=0
  while end>=4 and b[end-4:end]==bytes(4):end-=4;pad+=4
  assert end>=24 and b[end-2:end]==b'YZ'
  f=b[end-12:end];assert zlib.crc32(f[4:10])==struct.unpack_from('<I',f)[0]
  size=(struct.unpack_from('<I',f,4)[0]+1)*4;off=end-12-size;assert off>=12
  ix=b[off:off+size];assert len(ix)==size and ix[0]==0 and zlib.crc32(ix[:-4])==struct.unpack_from('<I',ix,size-4)[0]
  n,at=vli(ix,1);unpad=raw=0
  for _ in range(n):
   x,at=vli(ix,at);y,at=vli(ix,at);assert x>=5;unpad+=(x+3)&~3;raw+=y
  assert 0<=len(ix)-4-at<=3 and ix[at:-4]==bytes(len(ix)-4-at)
  start=off-12-unpad;assert start>=0 and b[start:start+6]==b'\xfd7zXZ\x00'
  h=b[start:start+12];assert h[6:8]==f[8:10] and zlib.crc32(h[6:8])==struct.unpack_from('<I',h,8)[0]
  res.append(dict(offset=start,wire=end-start,raw=raw,blocks=n,padding=pad,flags=h[7]));end=start
 return list(reversed(res))
rows=[]
for name,members in [
 ('one-trailing',[('nix-source',4096)]),
 ('mixed-no-pad',[('nix-source',0),('nix-dependent',0),('none',0)]),
 ('mixed-pad-holdout',[('crc32',4),('holdout-4MiB',4096),('empty',0),('nix-source',8)]),
 ('empty-interleaved',[('empty',8),('nix-dependent',0),('empty',4)])]:
 wire=b''.join(p[n].read_bytes()+bytes(k)for n,k in members);path=out/(name+'.xz');path.write_bytes(wire);streams=stream_index(wire)
 assert len(streams)==len(members)
 official=[]
 for line in subprocess.check_output(['xz','--robot','--list','-vv',str(path)],text=True).splitlines():
  f=line.split('\t')
  if f[0]=='stream':official.append(dict(offset=int(f[3]),wire=int(f[5]),raw=int(f[6]),blocks=int(f[2]),padding=int(f[9])))
 assert [{k:v for k,v in x.items()if k!='flags'} for x in streams]==official
 expect=hashlib.sha256();n=0
 for s,(member,pad) in zip(streams,members):
  body=wire[s['offset']:s['offset']+s['wire']];assert body==p[member].read_bytes()and pad==s['padding']
  dec=subprocess.Popen(['xz','-dc'],stdin=subprocess.PIPE,stdout=subprocess.PIPE);raw,_=dec.communicate(body);assert dec.returncode==0 and len(raw)==s['raw'];expect.update(raw);n+=len(raw)
 p2=subprocess.Popen(['xz','-dc',str(path)],stdout=subprocess.PIPE);h=hashlib.sha256();actual=0
 while b:=p2.stdout.read(1<<20):h.update(b);actual+=len(b)
 assert p2.wait()==0 and actual==n and h.digest()==expect.digest()
 rows.append(dict(name=name,path=str(path),wire=len(wire),raw=n,raw_sha=h.hexdigest(),wire_sha=hashlib.sha256(wire).hexdigest(),streams=streams))
print(json.dumps(rows,indent=2))
