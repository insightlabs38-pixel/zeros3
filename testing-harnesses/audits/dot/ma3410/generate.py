from pathlib import Path
import subprocess,sys
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3405/generate.py'),*sys.argv[1:]],check=True)
