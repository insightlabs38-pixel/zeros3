from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("var ma2985UseOrdinals")
b=s.index("func (s *Store) ma2985OrdinalMembership(",a)
c=s.index("// readVerifiedManifestRows",b)
w=s[b:c].replace("func (s *Store) ma2985OrdinalMembership(","func (s *Store) queryChunkRootMembership(",1)
assert "ma2985UseOrdinals" not in w
Path(sys.argv[2]).write_text(s[:a]+w+s[c:])
