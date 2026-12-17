from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4856-catalog-holdout-") as d:
    f=Path(d)/"prior.go"
    prior=Path(__file__).resolve().parent.parent/"ma4850/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="coldDecodesMA4850.Add(int64(pages.decodes))"
assert s.count(q)==1
s=s.replace(q,q+"""
			for {
				old:=maxDecodedHeldMA4856.Load()
				if int64(pages.retained)<=old || maxDecodedHeldMA4856.CompareAndSwap(old,int64(pages.retained)) {break}
			}
""")
s+="\nvar maxDecodedHeldMA4856 atomic.Int64\n"
b.write_text(s)
