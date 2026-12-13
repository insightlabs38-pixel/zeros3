from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2476/generate.py',str(p)],check=True)
s=p.read_text()
x='var ma2476Reuse bool\nvar ma2476Avoided atomic.Uint64\n\n'
assert s.count(x)==1
s=s.replace(x,'')
x='\t\tif cap(*h.verifyInput)>=size {ma2476Avoided.Add(uint64(size))}\n'
assert s.count(x)==1
s=s.replace(x,'')
x='h := &packHandles{}\n\t\tif ma2476Reuse{h.verifyInput=new([]byte)}'
assert s.count(x)==2
p.write_text(s.replace(x,'h := &packHandles{verifyInput: new([]byte)}'))
