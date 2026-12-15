from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3964/generate.py',str(a),str(b),str(c)],check=True)
s=b.read_text().replace('ma3964','ma3976')
x='candidateFit:=s.maintFitSpace(candidate,&cr)'
assert s.count(x)==1
s=s.replace(x,'if ma3976BeforeCandidate!=nil{ma3976BeforeCandidate(s)}\n    '+x)
b.write_text(s)
