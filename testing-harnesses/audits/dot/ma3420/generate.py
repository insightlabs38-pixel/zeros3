from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);b.write_bytes(a.read_bytes())
