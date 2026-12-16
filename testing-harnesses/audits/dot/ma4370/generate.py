from pathlib import Path
import subprocess,sys,tempfile
p,q,g=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4370-") as d:
 a=Path(d)/"f.go";subprocess.run([sys.executable,str(g),str(p),str(a)],check=True);s=a.read_text()
i=s.index('func ma4358CreditIndexed(')
a=s.index('\n',i)
s=s[:a]+'''
	if len(missing)==0 {
		stats.TotalChunks+=len(chunks)
		stats.ChunksReused+=len(chunks)
		return
	}'''+s[a:]
q.write_text(s)
