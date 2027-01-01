from pathlib import Path
import hashlib,json,random,subprocess,struct,gzip,zipfile,ctypes,ctypes.util,sys
import zstandard as zs
def sha(b):return hashlib.sha256(b).hexdigest()
def req(x,msg):
 if not x:raise ValueError(msg)
xx=ctypes.CDLL(ctypes.util.find_library('xxhash')).XXH64;xx.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_uint64];xx.restype=ctypes.c_uint64
def xxh(b):return xx(b,len(b),0)&0xffffffff
def parse(b,raw,checks):
 count,desc,magic=struct.unpack_from('<IBI',b,len(b)-9);req(magic==0x8f92eab1 and desc&0x7c==0 and bool(desc&128)==bool(checks),'seek footer');width=12 if checks else 8;at=len(b)-9-count*width-8;req(at>=0 and struct.unpack_from('<II',b,at)==(0x184d2a5e,count*width+9),'seek table');co,uo=0,0;rows=[]
 for i in range(count):
  c,d=struct.unpack_from('<II',b,at+8+i*width);req(c>0 and co+c<=at,'compressed extent');wire=b[co:co+c];plain=zs.ZstdDecompressor().decompress(wire,max_output_size=d);req(len(plain)==d and plain==raw[uo:uo+d],'actual independent frame')
  h=struct.unpack_from('<I',b,at+16+i*width)[0]if checks else None
  if checks:req(h==xxh(plain),'seek checksum')
  rows.append(dict(coff=co,csize=c,uoff=uo,usize=d,checksum=h,sha256=sha(wire)));co+=c;uo+=d
 req(co==at and uo==len(raw),'complete seek coverage');return at,rows
def main():
 root=Path(sys.argv[1]);root.mkdir(exist_ok=False);out=Path('studies/5282/out');sources=[]
 owner=Path('owner251/zeros3.go');go=Path('/tmp/zs-go1275/go/bin/go');bgzf=Path('/tmp/zs-bgzf-nifti5272-restored/full-photos.nii.gz');cifti=Path('/tmp/zs-cifti5269-restored/row_major.dconn.nii')
 g=go.read_bytes();sources=[('owner-go',owner.read_bytes(),dict(origin='exact DF251 owner',source_sha=sha(owner.read_bytes()))),('go-elf-slice',g[1<<20:3<<20],dict(origin='Go1.27.5 compiler ELF',full_sha=sha(g),offset=1<<20,bytes=2<<20)),('photo-nifti',gzip.decompress(bgzf.read_bytes()),dict(origin='5272 actual full-photo NIfTI BGZF',compressed_sha=sha(bgzf.read_bytes()))),('cifti-small',cifti.read_bytes(),dict(origin='5269 official test CIFTI original',source_sha=sha(cifti.read_bytes())))]
 results=[];manifest=[];queries_file=root/'queries.txt';qout=root/'queries.bin'
 with zipfile.ZipFile(out/'representative-seekable.zip','w',compression=zipfile.ZIP_STORED)as zip:
  for label,raw,source in sources:
   p=root/(label+'.raw');p.write_bytes(raw);rng=random.Random(5282);queries=[]
   for k in range(48):
    n=min(len(raw),(4096,65536,17,8192)[k%4]);o=(rng.randrange(max(1,len(raw)-n+1))if k%6 else min(max(0,len(raw)-n),max(0,(k//6)*(1<<18)-n//2)));queries.append((o,n))
   qplain=b''.join(raw[o:o+n]for o,n in queries);queries_file.write_text(''.join(f'{o} {n}\n'for o,n in queries));r=dict(label=label,bytes=len(raw),sha256=sha(raw),source=source,queries=[dict(offset=o,length=n,sha256=sha(raw[o:o+n]))for o,n in queries],query_concat_sha=sha(qplain),arms=[])
   ordinary=root/(label+'.ordinary.zst');subprocess.run(['zstd','-q','-3','-f',str(p),'-o',str(ordinary)],check=True);r['ordinary_zstd_bytes']=ordinary.stat().st_size
   for frame in (65536,262144,1048576,4194304):
    for checks in (0,1):
     wirep=root/f'{label}-{frame}-{checks}.zst';subprocess.run(['/tmp/zs-seekable5282','compress',str(p),str(wirep),str(frame),str(checks),'3'],check=True);wire=wirep.read_bytes();at,rows=parse(wire,raw,checks)
     subprocess.run(['/tmp/zs-seekable5282','queries',str(wirep),str(queries_file),str(qout)],check=True);req(qout.read_bytes()==qplain,'official seek queries')
     costs=[]
     for o,n in queries:
      selected=[x for x in rows if x['uoff']<o+n and x['uoff']+x['usize']>o];outbytes=bytearray()
      for x in selected:
       q=zs.ZstdDecompressor().decompress(wire[x['coff']:x['coff']+x['csize']],max_output_size=x['usize']);outbytes.extend(q[max(0,o-x['uoff']):min(x['usize'],o+n-x['uoff'])])
      req(bytes(outbytes)==raw[o:o+n],'selected index-only decode');costs.append(dict(encoded=sum(x['csize']for x in selected),decoded=sum(x['usize']for x in selected),frames=len(selected)))
     r['arms'].append(dict(frame=frame,checks=checks,bytes=len(wire),sha256=sha(wire),table_bytes=len(wire)-at,rows=rows,query_costs=costs,exact=True))
     if frame==262144 and checks==1:
      name=wirep.name;z=zipfile.ZipInfo(name,date_time=(2027,1,1,0,0,0));zip.writestr(z,wire);manifest.append(dict(path=name,bytes=len(wire),sha256=sha(wire)))
     wirep.unlink()
   ordinary.unlink();p.unlink();results.append(r)
 (out/'fixture-manifest.json').write_text(json.dumps(dict(archive_sha256=sha((out/'representative-seekable.zip').read_bytes()),files=manifest),indent=2)+'\n')
 print(json.dumps(results,indent=2,sort_keys=True))
if __name__=='__main__':main()
