from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3431/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
for name,end in [('func (srv *Server) handleBulkUpload(','func '),('func fetchBulkChunks(','// uploadBulkFrame posts')]:
 i=s.index(name)
 j=s.index(end,i+len(name))
 v=s[i:j]
 p='scratch := make([]byte, maxSyncChunkBytes)'
 assert v.count(p)==1,(name,s.count(p))
 v=v.replace(p,'''nScratch:=uint64(maxSyncChunkBytes)
    if ma3453BoundScratch.Load(){nScratch=min(nScratch,br.total)}
    scratch:=make([]byte,nScratch)''')
 s=s[:i]+v+s[j:]
i=s.index('func fetchBulkChunks(')
s=s[:i]+'var ma3453BoundScratch atomic.Bool\n\n'+s[i:]
b.write_text(s)
