from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
prior=Path(__file__).resolve().parent.parent/"ma4876/generate.py"
subprocess.run([sys.executable,str(prior),str(a),str(b)], check=True)
