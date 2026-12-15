from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3898/generate.py',str(a),str(b)],check=True)
s=b.read_text()
x='func (b *authRepBody) ReadAt(p []byte, off int64) (int, error) {'
assert s.count(x)==1
s=s.replace(x,x+'\n if ma3922ReadObserve!=nil {ma3922ReadObserve(b.rec.SHA,off,int64(len(p)))}')
b.write_text(s)
