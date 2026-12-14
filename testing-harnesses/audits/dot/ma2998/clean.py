from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) queryChunkRootMembership(")
b=s.index("\n\n// readVerifiedManifestRows",a)
p=s.index("func (s *Store) ma2996StreamMembership(",a)
q=s[p:b].replace("ma2996StreamMembership","queryChunkRootMembership",1).replace("ma2996Counter","reachabilityRootCounter")
assert "ma2996" not in q
q=q.replace("type reachabilityRootCounter struct {","""// reachabilityRootCounter visits each distinct root identity once per
// queried digest, without retaining or sorting every matching pair.
// Ordinals resolve immutable hit lists already held by this query.
type reachabilityRootCounter struct {""",1)
q=q.replace("\tbase := previous(first)","\t// Different rows can designate the same logical identity. Keep an\n\t// exact union without building a membership map for ordinary roots.\n\tbase := previous(first)",1)
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
