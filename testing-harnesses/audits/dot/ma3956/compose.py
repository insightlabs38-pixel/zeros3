from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.first.go')
try:
    subprocess.run([sys.executable,'ma3948/generate.py',str(a),str(c)],check=True)
    subprocess.run([sys.executable,'ma3952/generate.py',str(c),str(b)],check=True)
finally:
    c.unlink(missing_ok=True)
