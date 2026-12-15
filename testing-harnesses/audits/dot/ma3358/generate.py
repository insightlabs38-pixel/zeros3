"""Compose narrow prune input transforms from a pristine DF103 source."""
from pathlib import Path
from tempfile import TemporaryDirectory
import hashlib,subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
s=a.read_bytes()
segment=s[s.index(b'func (s *Store) planHistoryRemoval('):s.index(b'\n// histPending',s.index(b'func (s *Store) planHistoryRemoval('))]
assert hashlib.sha256(segment).hexdigest()=='9fc439874161d775a8648f4d006b68c8f30b9380ebdf53e388c8eb53cb4d54eb'
with TemporaryDirectory(dir=b.parent) as td:
    v,w=Path(td)/"streamed.go",Path(td)/"protected.go"
    for stage,x,y in (("ma3343",a,v),("ma3345",v,w),("ma3331",w,b)):
        subprocess.run([sys.executable,str(root/stage/"generate.py"),str(x),str(y)],check=True)
