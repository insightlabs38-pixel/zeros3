import zlib,struct,hashlib,pathlib,json,sys,csv
root=pathlib.Path(sys.argv[1]);wr=csv.writer(sys.stdout);wr.writerow(['fixture','block','strategy','serialized_bytes','full_exact','ranges_exact'])
for d in json.loads((root/'manifest.json').read_text()):
 x=(root/d['file']).read_bytes();assert hashlib.sha256(x).hexdigest()==d['sha256']
 for b in (4096,16384,65536):
  for strategy in (zlib.Z_DEFAULT_STRATEGY,zlib.Z_HUFFMAN_ONLY):
   parts=[];offs=[0]
   for i in range(0,len(x),b):
    c=zlib.compressobj(1,zlib.DEFLATED,15,8,strategy);v=c.compress(x[i:i+b])+c.flush()
    part=struct.pack('<II',min(b,len(x)-i),len(v))+v
    parts.append(part);offs.append(offs[-1]+len(part))
   blob=b'F8R1'+struct.pack('<BIII',0,b,len(x),len(parts))+struct.pack('<'+'I'*len(offs),*offs)+b''.join(parts)
   from lane_reference import decode
   got,_=decode(blob,d['dtype']);assert got==x
   for k in range(16):
    off=(k*4079+97)%(len(x)-1024);got,_=decode(blob,d['dtype'],off,1024);assert got==x[off:off+1024]
   wr.writerow([d['file'],b,'huffman_only' if strategy==zlib.Z_HUFFMAN_ONLY else 'default',len(blob),1,16])
