import pathlib,struct,json,hashlib,collections,random
import blosc2
import numpy as np
p=pathlib.Path(__file__).parent
s=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes()
rng=random.Random(2532)
a=np.frombuffer(s[:2**20],dtype=np.uint8)
families={'go-source':s[:2**20], 'repeated-go':s[40000:48000]*64, 'sparse-motion':np.array([(i//17)%2053 for i in range(131072)],dtype='<i4').tobytes(), 'weather-wave':(np.sin(np.arange(262144)*.01)*1000+2000).astype('<i4').tobytes(), 'far-copy':b''.join((s[i:i+9000]+rng.randbytes(9000))*2 for i in range(0,80000,9000))}
print('producer',blosc2.__version__,blosc2.VERSION_STRING)
rows=[]; packet=bytearray(); hashes={}
sha=lambda b:hashlib.sha256(b).hexdigest()
for name,body in families.items():
 hashes[name]=sha(body)
 for ts in (1,4):
  for split in (blosc2.SplitMode.ALWAYS_SPLIT,blosc2.SplitMode.NEVER_SPLIT):
   for bs in (32768,131072):
    for level in (1,5,9):
     c=blosc2.compress2(body,cparams=blosc2.CParams(codec=blosc2.Codec.BLOSCLZ,clevel=level,typesize=ts,blocksize=bs,nthreads=1,splitmode=split,filters=[blosc2.Filter.NOFILTER]*6))
     assert blosc2.decompress2(c)==body
     h=c[:32]; n,bsize,cb=struct.unpack_from('<III',c,4)
     if h[2]&2 or (h[31]>>4)&7:continue
     nb=(n+bsize-1)//bsize
     off=struct.unpack_from('<'+'I'*nb,c,32); so=sorted(off); end=dict(zip(so,so[1:]+[len(c)]))
     for k in range(nb):
      want=body[k*bsize:min(n,(k+1)*bsize)]
      if k not in (0,nb//2,nb-1):continue
      zc=c[off[k]:end[off[k]]]; i=0; streams=ts if not h[2]&16 and len(want)==bsize else 1
      assert len(want)%streams==0; each=len(want)//streams
      for l in range(streams):
       z=struct.unpack_from('<i',zc,i)[0];i+=4
       if z<=0:
        if z<0:i+=1
        continue
       q=zc[i:i+z];i+=z
       if z==each:continue
       v=want[l*each:(l+1)*each]
       rows.append(dict(family=name,off=len(packet),size=z,want=each,sha=sha(v),ts=ts,level=level,bs=bs,marker=q[0]>>5))
       packet.extend(q)
      assert i==len(zc)
(p/'payload.bin').write_bytes(packet); (p/'fixtures.json').write_text(json.dumps(dict(rows=rows,sha=sha(packet),sources=hashes),separators=(',',':'))+'\n')
print('streams',len(rows),'bytes',len(packet),'markers',collections.Counter(x['marker'] for x in rows),'families',collections.Counter(x['family'] for x in rows))
