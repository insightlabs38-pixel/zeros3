from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(root/"ma3240/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("var ma3240Fast atomic.Bool")
j=s.index("type digestTable struct",i)
sub=s[i:j]
assert sub.count("ma3240Fast.Load()&&obs==nil")==1
sub=sub.replace("var ma3240Fast atomic.Bool\n\n","").replace("ma3240Fast.Load()&&obs==nil","obs == nil")
assert "ma3240" not in sub
b.write_text(s[:i]+sub+s[j:])
