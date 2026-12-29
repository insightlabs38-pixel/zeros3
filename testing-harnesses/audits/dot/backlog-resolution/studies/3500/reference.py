# Independent fs-verity descriptor + Merkle wire and selected proof oracle.
import pathlib,sys,hashlib,json,struct,math
base=pathlib.Path(sys.argv[1]);d=base/'zs-fsverity3499'
ref=json.load(open(pathlib.Path(__file__).parent.parent/'3499/out/result.json'))
rows=[]
for x in ref['rows']:
 B=x['block'];alg=x['algorithm'];D=32 if alg=='sha256' else 64;salt=bytes.fromhex(x['salt']);S=salt.ljust(64 if D==32 else 128,b'\0') if salt else b''
 digest=lambda b:hashlib.new(alg,b).digest()
 H=lambda b:digest(S+b)
 p=pathlib.Path(x['source']);size=x['size'];assert p.stat().st_size==size
 hashes=[]
 with p.open('rb')as f:
  while b:=f.read(B):hashes.append(H(b.ljust(B,b'\0')))
 levels=[]
 while len(hashes)>1:
  raw=[b''.join(hashes[i:i+B//D]).ljust(B,b'\0') for i in range(0,len(hashes),B//D)];levels.append(raw);hashes=[H(b)for b in raw]
 root=hashes[0]if hashes else bytes(D)
 tree=b''.join(b for level in reversed(levels)for b in level)
 desc=bytearray(256);struct.pack_into('<BBBBIQ',desc,0,1,1 if D==32 else 2,B.bit_length()-1,len(salt),0,size);desc[16:16+D]=root;desc[80:80+len(salt)]=salt
 assert tree==(d/x['tree']).read_bytes() and desc==(d/x['descriptor']).read_bytes() and digest(desc).hex()==x['digest']
 checked=0
 if size:
  with p.open('rb')as f:
   count=math.ceil(size/B)
   for i in sorted({0,count//2,count-1,min(1,count-1),min(127,count-1),min(128,count-1)}):
    f.seek(i*B);data=f.read(B).ljust(B,b'\0');h=H(data);j=i
    for level in levels:
     raw=level[j//(B//D)];slot=j%(B//D);assert raw[slot*D:(slot+1)*D]==h;h=H(raw);j//=B//D
    assert h==root;checked+=1
 rows.append(dict(name=x['name'],algorithm=alg,block=B,salt=bool(salt),root=root.hex(),digest=x['digest'],tree_bytes=len(tree),selected_proofs=checked))
# The padding ambiguity is resolved by the descriptor length. Each external
# digest is exact, even where two actual file roots are deliberately equal.
for a in ['sha256','sha512']:
 for B in [1024,4096]:
  for salted in [False,True]:
   v={r['name']:r for r in rows if r['algorithm']==a and r['block']==B and r['salt']==salted}
   assert v['one']['root']==v['two']['root'] and v['one']['digest']!=v['two']['digest']
print(json.dumps(dict(rows=rows,exact_profiles=len(rows),selected_proofs=sum(x['selected_proofs']for x in rows),padding_alias_controls=8),indent=2))
