from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3668/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
assert s.count('var ma3668Mode int')==1
s=s.replace('var ma3668Mode int\n','',1).replace(' && ma3668Mode&1!=0','').replace(' && ma3668Mode&2!=0','')
x='if ma3668Mode!=0 && j-i>=8 {pool=make(chan *ma3668EntryScratch,workers)}'
assert s.count(x)==1
s=s.replace(x,'if off==0 && end==c.Rep.Size && j-i>=8 {pool=make(chan *ma3668EntryScratch,workers)}')
s=s.replace('ma3668EntryScratch','zipEntryReplayScratch').replace('ma3668ZipWrite','zipWriteWithScratch')
assert 'ma3668' not in s
b.write_text(s)
