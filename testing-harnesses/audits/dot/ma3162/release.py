#!/usr/bin/env python3
from pathlib import Path
import subprocess
import sys
subprocess.run([sys.executable,"ma3155/generate.py",sys.argv[1],"ma3143/generate.py",*sys.argv[2:]],check=True)
for name in sys.argv[2:4]:
    p=Path(name);s=p.read_text()
    assert "ma3143DonorCache" in s
    p.write_text(s.replace("ma3143DonorCache","scrubRepairDonors"))
