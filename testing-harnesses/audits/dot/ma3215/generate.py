from pathlib import Path
import subprocess, sys
base, out=map(Path, sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3213/generate.py"),str(base),str(out)],check=True)
source=out.read_text()
a=source.index("func (s *Store) authAvailable(")
b=source.index("type authVLoc struct",a)
s=source[a:b]
for name,eq in (("r"," == "),("fresh","==")):
 old=f"{name}.Form{eq}authFormPin && {name}.Depth{eq}0 && len({name}.Bases){eq}0"
 assert s.count(old)==1,(name,old)
 s=s.replace(old,old+f" && len({name}.Pieces) <= 16")
out.write_text(source[:a]+s+source[b:])
