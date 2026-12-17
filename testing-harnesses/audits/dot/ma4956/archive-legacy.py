"""Archive only the original qualifying normal binary from the closed MA4956."""
from pathlib import Path
import gzip
import hashlib
import os
import re
import runpy
import shutil
import tempfile
import subprocess
stage=Path("ma4956")
assert (stage/"run.exit").read_text().strip()=="0"
assert (stage/"raw"/"normal-lane.txt").read_text().strip()=="legacy"
tool=runpy.run_path("run-tools/pack-closed-engines.py")
checked,durable=tool["checked"],tool["durable"]
src=stage/"tmp"/"owner-focus.test"
old=checked(stage/"raw"/"legacy-focus-binary.sha256").decode().strip()
assert re.fullmatch("[0-9a-f]{64}",old)
if src.exists():
    data=checked(src)
    assert hashlib.sha256(data).hexdigest()==old
    assert shutil.disk_usage("/tmp").free>144<<20
    temp=Path(tempfile.mkdtemp(prefix="zeros3-fingerprinted-tests.",dir="/tmp"))
    archive=temp/(src.name+".gz")
    durable(archive,data,True)
    assert gzip.decompress(checked(archive))==data and checked(src)==data
    pointer=src.with_name(src.name+".gz")
    pointer.symlink_to(archive)
    parent=os.open(src.parent,os.O_RDONLY|os.O_DIRECTORY)
    try: os.fsync(parent)
    finally: os.close(parent)
    src.unlink()
    print("Original normal proof archived byte-exactly:",old)
subprocess.run(["python3",str(stage/"recover-focus.py"),str(stage)],check=True)
