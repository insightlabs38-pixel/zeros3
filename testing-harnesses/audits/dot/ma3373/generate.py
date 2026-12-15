from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3372/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
i=s.index("func ma3372SelectStoredHistory(")
v=s[i:]
q="            out=append(out,e)"
assert v.count(q)==1
v=v.replace(q,"""            if out==nil&&ma3373Reserve.Load(){out=make([]*historyVersionEntry,0,min(8,nEligible-i))}
            out=append(out,e)""")
b.write_text(s[:i]+v+"\nvar ma3373Reserve atomic.Bool\n")
