from pathlib import Path
import subprocess,sys,tempfile
p,q,trial=map(Path,sys.argv[1:]);s=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4382-') as d:
 tmp=Path(d)/'trial.go'
 subprocess.run([sys.executable,str(trial),str(p),str(tmp)],check=True)
 z=tmp.read_text()
i=z.index('func usagesFromCountsSparse(');j=z.index('\n}',i)+3
f=z[i:j].replace('func usagesFromCountsSparse(st *packState, counts []usageCount,guard bool)', 'func usagesFromCounts(st *packState, counts []usageCount)')
f=f.replace('guard&&dropped<len(st.packs)/8','dropped<len(st.packs)/8').replace('return usagesFromCounts(st,counts)','return usagesFromCountsFull(st,counts)')
assert 'guard' not in f and 'return usagesFromCountsFull(' in f
i=s.index('func usagesFromCounts(');j=s.index('\n}',i)+3
old=s[i:j].replace('func usagesFromCounts(', 'func usagesFromCountsFull(')
q.write_text(s[:i]+old+'\n'+f+s[j:])
