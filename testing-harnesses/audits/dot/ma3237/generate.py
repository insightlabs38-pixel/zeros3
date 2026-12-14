from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/"ma3228/generate.py"),str(a),str(b)],check=True)
subprocess.run([sys.executable,str(p/"ma2430/generate.py"),str(b),"--clean"],check=True)
