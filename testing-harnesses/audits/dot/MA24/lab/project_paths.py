"""Create namespace-only holds from the exact published source archive."""
from pathlib import Path
import sys
import tarfile

with tarfile.open(sys.argv[1],"r:gz") as archive:
    keys=sorted({m.name.removeprefix("go/") for m in archive if m.isfile()})
assert len(keys)>8000 and all(k and not k.startswith('/') and '\n' not in k for k in keys)
Path(sys.argv[2]).write_text('\n'.join(keys)+'\n')
