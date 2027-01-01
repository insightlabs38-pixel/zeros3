from pathlib import Path
import json,struct,random,subprocess,hashlib,ctypes,ctypes.util
import zstandard as zs
def sha(b):return hashlib.sha256(b).hexdigest()
def req(x,msg):
 if not x:raise ValueError(msg)
xx=ctypes.CDLL(ctypes.util.find_library('xxhash')).XXH64;xx.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_uint64];xx.restype=ctypes.c_uint64
def parse(b,raw):
 count,desc,magic=struct.unpack_from('<IBI',b,len(b)-9);req(magic==0x8f92eab1 and desc&0x7c==0,'footer');checks=bool(desc&128);w=12 if checks else 8;at=len(b)-9-w*count-8;req(struct.unpack_from('<II',b,at)==(0x184d2a5e,w*count+9),'table')
 rows=[];co=uo=0
 for i in range(count):
  c,d=struct.unpack_from('<II',b,at+8+i*w);wire=b[co:co+c];req(c>0 and len(wire)==c and co+c<=at,'frame extent');m=struct.unpack_from('<I',wire)[0];skip=m&0xfffffff0==0x184d2a50
  if skip:req(d==0 and c>=8 and struct.unpack_from('<I',wire,4)[0]+8==c,'skippable extent');a=b''
  else:a=zs.ZstdDecompressor().decompress(wire,max_output_size=d)
  req(len(a)==d and a==raw[uo:uo+d],'decoded extent');h=struct.unpack_from('<I',b,at+16+i*w)[0]if checks else None
  if checks:req(h==xx(a,len(a),0)&0xffffffff,'checksum')
  rows.append(dict(coff=co,csize=c,uoff=uo,usize=d,checksum=h,skip=skip,sha256=sha(wire)));co+=c;uo+=d
 req(co==at and uo==len(raw),'coverage')
 return desc,rows
def main():
 raw=Path('owner251/zeros3.go').read_bytes()[:1048576];rng=random.Random(5284);queries=[]
 for k in range(64):
  n=(4096,17,32768,113)[k%4];o=rng.randrange(len(raw)-n+1)if k%4 else min(len(raw)-n,(k//4)*65536+16384-5);queries.append((o,n))
 qpath=Path('/tmp/zs-mixed5284-queries.txt');qpath.write_text(''.join(f'{o} {n}\n'for o,n in queries));qout=Path('/tmp/zs-mixed5284-output.bin');expect=b''.join(raw[o:o+n]for o,n in queries)
 summary=[]
 for p in sorted(Path('studies/5284/out').glob('mixed-*.zst')):
  b=p.read_bytes();desc,rows=parse(b,raw);subprocess.run(['/tmp/zs-seekable5282','queries',str(p),str(qpath),str(qout)],check=True);req(qout.read_bytes()==expect,'official range')
  summary.append(dict(label=p.name,bytes=len(b),sha256=sha(b),desc=desc,raw_sha=sha(raw),raw_bytes=len(raw),skippable=sum(x['skip']for x in rows),empty_normal=sum(x['usize']==0 and not x['skip']for x in rows),rows=rows,queries=[dict(offset=o,length=n,sha256=sha(raw[o:o+n]))for o,n in queries],query_concat_sha=sha(expect),exact=True))
 print(json.dumps(summary,indent=2,sort_keys=True))
if __name__=='__main__':main()
