"""Use disjoint bytes from the pinned DF58 release archive as immutable companions."""
from pathlib import Path
import hashlib,sys
source,out=map(Path,sys.argv[1:])
size=2<<20
starts=(3<<20,9<<20,15<<20)
with source.open("rb") as f:
 for i,off in enumerate(starts):
  f.seek(off)
  b=f.read(size)
  assert len(b)==size
  (out/f"companion-{i}.bin").write_bytes(b)
  print(i,off,len(b),hashlib.sha256(b).hexdigest())
