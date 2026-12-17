from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4842-h2-holdout-") as d:
    f=Path(d)/"owner.go"
    prior=Path(__file__).resolve().parent.parent/"ma4836/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
q="if serveCanonicalRowsMA4836 {"
assert s.count(q)==1
s=s.replace(q,"if serveCanonicalRowsMA4842.Load() {")
q="var serveCanonicalRowsMA4836 bool"
assert s.count(q)==1 and '"sync/atomic"' in s
s=s.replace(q,"var serveCanonicalRowsMA4842 atomic.Bool")
b.write_text(s)
