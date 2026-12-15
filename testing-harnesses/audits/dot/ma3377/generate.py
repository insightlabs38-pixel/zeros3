"""Add an untouched DF103 ordinary decoder to the shared-decoder lab binary."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3376/generate.py"),str(a),str(b)],check=True)
old=a.read_text()
i=old.index("func (g *nsGen) decodeHistory(")
j=old.index("\n// skipRef",i)
control=old[i:j].replace("func (g *nsGen) decodeHistory(","func (g *nsGen) ma3377LegacyDecode(",1)
assert control.count("v.manifestUUID, v.etag = r.identity(flags)")==1
b.write_text(b.read_text()+"\n"+control)
