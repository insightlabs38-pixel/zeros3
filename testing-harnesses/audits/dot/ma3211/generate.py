from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
b.write_bytes(a.read_bytes())
for n in ("ma2410","ma2411"):
 subprocess.run([sys.executable,str(p/n/"generate.py"),str(b)],check=True)
