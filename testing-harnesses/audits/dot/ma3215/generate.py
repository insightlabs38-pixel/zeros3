from pathlib import Path
import subprocess, sys
base, out=map(Path, sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3213/generate.py"),str(base),str(out)],check=True)
s=out.read_text()
for name in ("r","fresh"):
 old=f"{name}.Depth == 0 && len({name}.Bases) == 0"
 assert s.count(old)==1
 s=s.replace(old,old+f" && len({name}.Pieces) <= 16")
out.write_text(s)
