#!/usr/bin/env python3
"""Isolated check: restore a published receipt without any run.exit, then edit it."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

root=Path(__file__).resolve().parent.parent
with tempfile.TemporaryDirectory(prefix="zeros3-receipt-smoke-") as d:
    w=Path(d)
    kit=w/"recovery-pack-audit"
    kit.mkdir()
    shutil.copyfile(root/"recovery-pack-audit/resume-maintenance.py",kit/"resume-maintenance.py")
    name="ma3169/raw/native.log"
    b=b"MA3169 exact reopened optimizer output\n"+b"nonzero_locality=\n"*4
    f=w/name
    f.parent.mkdir(parents=True)
    f.write_bytes(b)
    sha=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest()
    pins=w/"external-pinned-queue.json"
    pins.write_text(json.dumps({"inputs":{name:{"blob":sha,"source":name}}}))
    base=[sys.executable,str(root/"run-tools/check-stage-receipts.py"),str(w),"--pins",str(pins)]
    for phase,expected,status in (("ma3169",0,"durable_reuse"),("ma3198",75,"untracked")):
        cmd=subprocess.run(base+[phase],capture_output=True,text=True)
        if cmd.returncode!=expected or status not in cmd.stdout:
            raise SystemExit((phase,expected,cmd.returncode,cmd.stdout,cmd.stderr))
        print(cmd.stdout.strip())
    f.write_bytes(b+b"changed\n")
    cmd=subprocess.run(base+["ma3169"],capture_output=True,text=True)
    if cmd.returncode!=75 or "receipt_diverged" not in cmd.stdout:
        raise SystemExit((cmd.returncode,cmd.stdout,cmd.stderr))
    print(cmd.stdout.strip())
    if list(w.rglob("run.exit")):
        raise SystemExit("helper should not create any local success markers")
    print("exact markerless reuse, untracked rejection and divergence refusal")
