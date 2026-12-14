from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
with tempfile.TemporaryDirectory(dir=b.parent) as td:
    t=Path(td)/"flat.go"
    subprocess.run([sys.executable,str(root/"ma3276/generate.py"),str(a),str(t)],check=True)
    subprocess.run([sys.executable,str(root/"ma3291/generate.py"),str(t),str(b)],check=True)
s=b.read_text().replace("var ma3291Direct atomic.Bool\n\n","").replace("ma3291NoMemo","skipPieceMemo")
i=s.index("    if ma3291Direct.Load() {")
j=s.index("\t\tscanInOrder(body)",i) if "\t\tscanInOrder(body)" in s[i:i+1200] else s.index("\tscanInOrder(body)",i)
piece=s[i:j]
p=piece.index("\n        if p,ok:=")
q=piece.rindex("\n    }")
s=s[:i]+piece[p+1:q]+"\n"+s[j:]
assert "ma3291" not in s
b.write_text(s)
