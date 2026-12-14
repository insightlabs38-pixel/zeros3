from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess
import sys
with TemporaryDirectory() as p:
    src=Path(p)/'narrow.go'
    subprocess.run([sys.executable,'ma3132/generate.py',sys.argv[1],str(src)],check=True)
    s=src.read_text()
    assert s.count('ma3132BindScrubTargets')==2
    Path(sys.argv[2]).write_text(s.replace('ma3132BindScrubTargets','bindScrubRepairPacks'))
