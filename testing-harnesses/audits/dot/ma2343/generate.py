from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
root=Path(__file__).resolve().parent.parent
for ma in ("ma2337","ma2328","ma2339"):
 subprocess.run([sys.executable,str(root/ma/"generate.py"),str(p)],check=True)
