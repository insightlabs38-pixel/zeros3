"""Limit directory lifetime changes to pure generation proof, not queries."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index("func openVerifiedAuthSimilarityRun(")
j=s.index("func (s *Store) publishAuthSimilarityStage(",i)
v=s[i:j].replace("func openVerifiedAuthSimilarityRun(","func ma1929Verified(")
v=v.replace("openAuthSimilarityRun(f, st.Size())","ma1929Open(f, st.Size())")
s=s[:j]+v+s[j:]
i=s.index("func (s *Store) readAuthSimilarityGeneration(")
j=s.index("func verifyAuthSimilarityCatalog(",i)
v=s[i:j]
old="run, err := openVerifiedAuthSimilarityRun(f, report, desc)"
assert v.count(old)==1
v=v.replace(old,"""var run *authSimilarityRun
  if ma1929Mode!=0{run,err=ma1929Verified(f,report,desc)}else{run,err=openVerifiedAuthSimilarityRun(f,report,desc)}""")
p.write_text(s[:i]+v+s[j:])
