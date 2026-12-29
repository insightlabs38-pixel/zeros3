import pathlib,sys,json,hashlib,lzma,gzip
base=pathlib.Path(sys.argv[1]);d=base/'zs-xz-delta3615';d.mkdir(exist_ok=True)
src={'fashion-idx':gzip.open(base/'zs-fashion3319/t10k-images-idx3-ubyte.gz','rb').read(256<<10),'elf-bash':(base/'zs-squashfs3511/bin3518/bash').open('rb').read(256<<10),'nar':(base/'zs-nar3543/original.nar').open('rb').read(256<<10)}
sha=lambda b:hashlib.sha256(b).hexdigest()
def vli(b,i):
 n=0
 for j in range(9):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:return n,i
 raise ValueError('vli')
def extract(p):
 hs=(p[12]+1)*4;h=p[12:12+hs];flags=h[1];i=2
 if flags&64:_,i=vli(h,i)
 if flags&128:_,i=vli(h,i)
 fl=[]
 for _ in range((flags&3)+1):
  typ,i=vli(h,i);n,i=vli(h,i);fl.append((typ,h[i:i+n]));i+=n
 assert [x[0]for x in fl]==[3,33];dist=fl[0][1][0]+1;dp=fl[1][1][0];dictionary=(2|(dp&1))<<(dp//2+11)
 at=12+hs;i=at
 while True:
  ctl=p[i];i+=1
  if ctl==0:break
  if ctl in (1,2):n=int.from_bytes(p[i:i+2],'big')+1;i+=2+n
  else:n=int.from_bytes(p[i+2:i+4],'big')+1;i+=4+int(ctl>=192)+n
 raw=lzma.decompress(p);filtered=lzma.decompress(p[at:i],format=lzma.FORMAT_RAW,filters=[dict(id=lzma.FILTER_LZMA2,dict_size=dictionary)])
 assert len(raw)==len(filtered);return dist,filtered,raw
rows=[]
for tag,raw in src.items():
 (d/(tag+'.raw')).write_bytes(raw);baseline=lzma.compress(raw,format=lzma.FORMAT_XZ,filters=[dict(id=lzma.FILTER_LZMA2,dict_size=65536)],check=lzma.CHECK_CRC32)
 for dist in (1,2,4,8,16,256):
  blob=lzma.compress(raw,format=lzma.FORMAT_XZ,filters=[dict(id=lzma.FILTER_DELTA,dist=dist),dict(id=lzma.FILTER_LZMA2,dict_size=65536)],check=lzma.CHECK_CRC32);v,pre,out=extract(blob);assert v==dist and out==raw
  name=f'{tag}-{dist}';(d/(name+'.filtered')).write_bytes(pre);(d/(name+'.xz')).write_bytes(blob)
  rows.append(dict(name=name,source=tag,distance=dist,size=len(raw),raw_sha=sha(raw),filtered_sha=sha(pre),wire=len(blob),wire_sha=sha(blob),baseline=len(baseline)))
print(json.dumps(rows,indent=2))
