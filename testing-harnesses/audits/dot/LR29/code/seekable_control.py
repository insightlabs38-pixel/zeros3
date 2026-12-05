"""Official seekable-frame layout on identical plaintext; not original-wire replay."""
import hashlib, pathlib,struct,subprocess,sys,csv
p=pathlib.Path(sys.argv[1])
out=csv.writer(sys.stdout,lineterminator='\n')
out.writerow(['family','level','plain','granularity','frame_count','whole_bytes','seekable_bytes','table_bytes','archive_overhead_pct','sha256'])
def zstd(b,level):
 return subprocess.run(['zstd','-q','-T1',f'-{level}','--check','-c'],input=b,stdout=subprocess.PIPE,check=True).stdout
def decode(b):
 return subprocess.run(['zstd','-q','-d','-c'],input=b,stdout=subprocess.PIPE,check=True).stdout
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
  out.writerow([name,lvl,len(raw),n,count,len(whole),len(archive),len(table),round(100*(len(archive)/len(whole)-1),4),hashlib.sha256(archive).hexdigest()])
