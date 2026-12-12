from pathlib import Path
import subprocess,sys
subprocess.run([sys.executable,'ma2215/generate.py',str(Path(sys.argv[1]))],check=True)
