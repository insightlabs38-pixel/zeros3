from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
here=Path(__file__).resolve().parent
root=here.parent
inter=b.with_name("point.go")
subprocess.run([sys.executable,str(root/"ma3209/generate.py"),str(a),str(inter)],check=True)
subprocess.run([sys.executable,str(root/"ma3211/generate.py"),str(inter),str(b)],check=True)
