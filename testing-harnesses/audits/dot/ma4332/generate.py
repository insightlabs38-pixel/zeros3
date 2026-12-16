from pathlib import Path
import subprocess,sys,tempfile
p,q,experiment=map(Path,sys.argv[1:])
source=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4332-') as d:
 f=Path(d)/'generated.go'
 subprocess.run([sys.executable,str(experiment),str(p),str(f)],check=True)
 new=f.read_text()
a=source.index('func (s *Store) ListObjectsV2(')
b=source.index('// =============================================================================',a)
old=source[a:b]
i=new.index('// ma4320SeekForward only handles')
j=new.index('// =============================================================================',i)
helper=new[i:j].replace('ma4320SeekForward','seekForwardKeepPage')
x='view.seek(nsKey(bucket, end))'
assert old.count(x)==1
q.write_text(source[:a]+old.replace(x,'view.seekForwardKeepPage(nsKey(bucket, end))')+helper+source[b:])
