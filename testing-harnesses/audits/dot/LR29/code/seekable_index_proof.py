"""Official seekable-frame layout on identical plaintext; not original-wire replay."""
import hashlib, pathlib,struct,subprocess,sys,csv
p=pathlib.Path(sys.argv[1])
out=csv.writer(sys.stdout,lineterminator='\n')
out.writerow(['family','level','plain','granularity','frame_count','whole_bytes','seekable_bytes','table_bytes','archive_overhead_pct','sha256','range_checks'])
def zstd(b,level):
 return subprocess.run(['zstd','-q','-T1',f'-{level}','--check','-c'],input=b,stdout=subprocess.PIPE,check=True).stdout
def decode(b):
 return subprocess.run(['zstd','-q','-d','-c'],input=b,stdout=subprocess.PIPE,check=True).stdout
def prove_index(b,raw):
 count,flags,magic=struct.unpack_from('<IBI',b,len(b)-9)
 assert flags==0 and magic==0x8F92EAB1
 table=len(b)-17-8*count
 marker,body=struct.unpack_from('<II',b,table)
 assert marker==0x184D2A5E and body==8*count+9
 entries=list(struct.iter_unpack('<II',b[table+8:-9]))
 c=0; p=0; positions=[]
 for compressed,plain in entries:
  positions.append((c,p,compressed,plain))
  c+=compressed; p+=plain
 assert c==table and p==len(raw)
 starts=sorted(set((0,max(0,entries[0][1]-23),len(raw)//4,len(raw)//2,3*len(raw)//4,max(0,len(raw)-4096))))
 for x in starts:
  end=min(len(raw),x+4096)
  out=bytearray()
  for c,p,comp,plain in positions:
   lo,hi=max(x,p),min(end,p+plain)
   if lo<hi:
    dec=decode(b[c:c+comp]); assert len(dec)==plain
    out.extend(dec[lo-p:hi-p])
  assert out==raw[x:end]
 return len(starts)
for name,lvl in [('lua',3),('nginx',7),('zstd-src-fragment',5),('http-fast',1),('http-dense',16)]:
 raw=(p/f'{name}.tar').read_bytes()
 whole=zstd(raw,lvl)
 assert decode(whole)==raw
 for n in (16<<10,64<<10,256<<10,1<<20):
  # Retain the exact official index overhead and verify the file as well as individual frames.
  archive=bytearray(); rows=bytearray(); count=0
  for start in range(0,len(raw),n):
   b=raw[start:start+n]
   frame=zstd(b,lvl)
   if count%17==0: assert decode(frame)==b
   archive.extend(frame)
   rows.extend(struct.pack('<II',len(frame),len(b)))
   count+=1
  rows.extend(struct.pack('<IBI',count,0,0x8F92EAB1))
  table=struct.pack('<II',0x184D2A5E,len(rows))+rows
  archive.extend(table)
  assert decode(archive)==raw
  out.writerow([name,lvl,len(raw),n,count,len(whole),len(archive),len(table),round(100*(len(archive)/len(whole)-1),4),hashlib.sha256(archive).hexdigest(),prove_index(archive,raw)])
