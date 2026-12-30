import pathlib,sys,json,random,collections
s=pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0];exec(s)
out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True);rng=random.Random(4182);rows=[]
for w in (1,2,4):
 mask=(1<<(w*8))-1
 for n in (1,15,16,17,31,32,33,63,64,65,513):
  for kind in ('constant','alternating','uniform'):
   if kind=='constant':v=[mask]*n
   elif kind=='alternating':v=[(mask if i%2==0 else 0) if i%4<2 else (1<<(w*8-1) if i%2==0 else (1<<(w*8-1))-1) for i in range(n)]
   else:v=[rng.getrandbits(w*8) for _ in range(n)]
   raw=b''.join(x.to_bytes(w,'big') for x in v)
   for block in (16,32,64):
    wire=comp(raw,w,block);d,m=reference(wire,w,block,n);assert d==raw and uncomp(wire,w,block,n)==raw
    i=len(rows);f='cw-'+str(i)+'.bin';p='cp-'+str(i)+'.bin';(out/f).write_bytes(wire);(out/p).write_bytes(raw)
    rows.append(dict(name=f'{w}/{n}/{kind}/{block}',kind='controlled '+kind,width=w,block=block,count=n,wire=f,decoded=p,wireSHA=sha(wire),decodedSHA=sha(raw),wireBytes=len(wire),decodedBytes=len(raw),reencodeExact=True,modes=m))
print(json.dumps(rows,separators=(',',':')))
