#!/usr/bin/env python3
import resource
import subprocess
import sys
from pathlib import Path
run = subprocess.run(sys.argv[2:], check=False)
peak = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss
Path(sys.argv[1]).write_text(f"LR38RSS peak_kib={peak}\n")
raise SystemExit(run.returncode)
