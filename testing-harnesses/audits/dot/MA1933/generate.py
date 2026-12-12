"""Expose a test-only choice between already-supported run geometries."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index("func writeAuthSimilarityRun(")
j=s.index("type authSimilarityStageReport struct",i)
v=s[i:j].replace("func writeAuthSimilarityRun(w io.Writer, generation uint64, entries []authSimilarityEntry)","func ma1933Write(w io.Writer, generation uint64, entries []authSimilarityEntry,prefix int)")
assert v.count("authSimilarityGeometryFor(len(entries))")==1
v=v.replace("authSimilarityGeometryFor(len(entries))","authSimilarityGeometry(prefix)")
p.write_text(s[:j]+v+s[j:])
