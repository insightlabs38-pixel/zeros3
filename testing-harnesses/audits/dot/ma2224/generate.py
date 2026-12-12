from pathlib import Path
import subprocess,sys
subprocess.run([sys.executable,'ma2218/generate.py',str(Path(sys.argv[1]))],check=True)
