from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3453/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='var ma3453BoundScratch atomic.Bool\n\n'
y='''nScratch:=uint64(maxSyncChunkBytes)
    if ma3453BoundScratch.Load(){nScratch=min(nScratch,br.total)}
    scratch:=make([]byte,nScratch)'''
assert s.count(x)==1 and s.count(y)==2
s=s.replace(x,'').replace(y,'''// Each record's cumulative length is checked against the frame
    // total before bulkReader.next uses this scratch.
    scratch:=make([]byte,min(uint64(maxSyncChunkBytes),br.total))''')
assert 'ma3453' not in s
b.write_text(s)
