"""Independent standard exfatprogs read-only fsck and separate content extractor.
No mount, no device access; ordinary owned volume image only.
"""
from pathlib import Path
import hashlib,struct,sys,json,os,subprocess
image,plan=Path(sys.argv[1]),json.loads(Path(sys.argv[2]).read_text())
p=subprocess.run([os.environ.get('EXFAT723_FSCK','/tmp/zs-exfat723-tool/usr/sbin/fsck.exfat'),'-n',str(image)],check=True,capture_output=True,text=True)
print(p.stdout.strip())
U16=lambda a,o:struct.unpack_from('<H',a,o)[0]
U32=lambda a,o:struct.unpack_from('<I',a,o)[0]
U64=lambda a,o:struct.unpack_from('<Q',a,o)[0]
def checksum(a,bits,skip=()):
 v=0
 for i,x in enumerate(a):
  if i in skip:continue
  v=((v>>1)|(v&1)<<(bits-1))+x;v&=(1<<bits)-1
 return v
expected={x['path']:x for x in plan['files']};file_seen=set();dir_seen=set();used=set()
with image.open('rb') as f:
 def rd(off,n):f.seek(off);b=f.read(n);assert n==len(b);return b
 boot=rd(0,24*512);b=boot[:512];assert b[3:11]==b'EXFAT   ' and b[510:512]==b'\x55\xaa'
 bs=2**b[108];cb=bs*(2**b[109]);assert cb==4096 and b[110]==1 and image.stat().st_size==U64(b,72)*bs==plan['size']
 fo,fl,ho,cc,rc=struct.unpack_from('<5I',b,80);data=ho*bs
 for off in (0,12*bs):
  assert checksum(boot[off:off+11*bs],32,(106,107,112))==U32(boot,off+11*bs)
  assert boot[off+11*bs:off+12*bs]==struct.pack('<I',U32(boot,off+11*bs))*(bs//4)
 fat=rd(fo*bs,fl*bs)
 def ofs(c):assert 2<=c<cc+2;return data+(c-2)*cb
 def mark(c):assert 2<=c<cc+2 and c not in used;used.add(c)
 def seq(c,contig=False,length=None):
  if length==0:assert c==0;return []
  if contig:
   assert length is not None and length>0
   out=list(range(c,c+(length+cb-1)//cb))
   for x in out:mark(x)
   return out
  out=[]
  while True:
   mark(c);out.append(c);n=U32(fat,c*4)
   if n>=0xfffffff8:break
   assert 2<=n<cc+2;c=n
  if length is not None:assert len(out)==(length+cb-1)//cb
  return out
 rcseq=seq(rc);rootbuf=b''.join(rd(ofs(c),cb) for c in rcseq)
 bitmap=upcase=None
 for j in range(0,len(rootbuf),32):
  a=rootbuf[j:j+32]
  if a[0]==0:break
  if a[0]==0x81:bitmap=a
  if a[0]==0x82:upcase=a
 assert bitmap is not None and upcase is not None
 bm=b''.join(rd(ofs(c),cb) for c in seq(U32(bitmap,20),length=U64(bitmap,24)))[:U64(bitmap,24)]
 ud=b''.join(rd(ofs(c),cb) for c in seq(U32(upcase,20),length=U64(upcase,24)))[:U64(upcase,24)]
 assert checksum(ud,32)==U32(upcase,4)
 # Independent decoding of the spec's identity-run encoding.
 tbl={};i=0;pos=0
 while pos<len(ud):
  val=U16(ud,pos);pos+=2
  if val==0xffff and i<0xffff:
   count=U16(ud,pos);pos+=2
   for j in range(i,i+count):tbl[j]=j
   i+=count
  else:tbl[i]=val;i+=1
 assert len(tbl)==65536
 def inspect(buf,prefix):
  pos=0
  while pos<len(buf):
   first=buf[pos:pos+32]
   if first[0]==0:return
   if first[0]!=0x85:pos+=32;continue
   count=first[1];es=buf[pos:pos+32*(count+1)];assert len(es)==32*(count+1)
   assert checksum(es,16,(2,3))==U16(es,2)
   st=es[32:64];assert st[0]==0xc0 and st[1]&1
   ln=st[3];assert count==1+(ln+14)//15
   words=[]
   for j in range(2,count+1):
    a=es[j*32:(j+1)*32];assert a[0]==0xc1
    words.extend(struct.unpack('<15H',a[2:32]))
   assert all(x==0 for x in words[ln:]);words=words[:ln]
   upper=b''.join(struct.pack('<H',tbl[w]) for w in words);assert checksum(upper,16)==U16(st,4)
   name=b''.join(struct.pack('<H',x) for x in words).decode('utf-16le')
   path=prefix+'/'+name if prefix else name
   size=U64(st,24);valid=U64(st,8);c=U32(st,20)
   assert valid==size
   if U16(first,4)&16:
    assert path not in dir_seen and size%cb==0;dir_seen.add(path)
    children=seq(c,bool(st[1]&2),size);inspect(b''.join(rd(ofs(x),cb) for x in children),path)
   else:
    assert path in expected and path not in file_seen and size==expected[path]['size'];file_seen.add(path);h=hashlib.sha256()
    allc=seq(c,bool(st[1]&2),size);left=size
    for x in allc:
     n=min(left,cb);h.update(rd(ofs(x),n));left-=n
    assert left==0 and h.hexdigest()==expected[path]['sha256']
   pos+=32*(count+1)
 inspect(rootbuf,'')
 alloc={c+2 for c in range(cc) if bm[c//8]>>(c%8)&1};assert alloc==used and len(used)==plan['allocated_clusters']
 assert file_seen==set(expected) and dir_seen==set(plan['directories'])
 print('independent exFAT extraction and complete source SHAs PASS',len(file_seen),len(dir_seen),len(used))
