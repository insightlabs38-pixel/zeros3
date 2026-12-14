#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys
subprocess.run([sys.executable,"ma3152/generate.py",*sys.argv[1:]],check=True)
p=Path(sys.argv[2]);s=p.read_text()
anchor="type scrubProofScratch struct {"
assert s.count(anchor)==1
s=s.replace(anchor,'''// scrubProofScratch belongs to one scrub worker. Only the synchronous
// verifier uses these buffers; calls that lend bytes to an accept
// callback do not borrow them from another pack.
'''+anchor,1)
p.write_text(s)
