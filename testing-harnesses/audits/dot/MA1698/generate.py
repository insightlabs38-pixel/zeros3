from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for n in (1687,1684,1694):
 subprocess.run([sys.executable,f"ma{n}/generate.py",str(p)],check=True)
