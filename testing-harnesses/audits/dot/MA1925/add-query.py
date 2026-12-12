"""Thread the existing retained-directory decision into private query opens."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index("func openVerifiedAuthSimilarityRun(")
j=s.index("func (s *Store) publishAuthSimilarityStage(",i)
v=s[i:j].replace("func openVerifiedAuthSimilarityRun(","func ma1925Verified(")
assert v.count("openAuthSimilarityRun(f, st.Size())")==1
v=v.replace("openAuthSimilarityRun(f, st.Size())","ma1925Open(f, st.Size())")
s=s[:j]+v+s[j:]
i=s.index("func openAuthSimilarityQuery(")
j=s.index("func (q *authSimilarityQuery) close(",i)
v=s[i:j]
old="run, err := openVerifiedAuthSimilarityRun(f, report, desc)"
assert v.count(old)==1
v=v.replace(old,"""var run *authSimilarityRun
  if ma1925Mode!=0 && i < len(report.Runs)-authSimilarityCachedDirectories {
   run,err=ma1925Verified(f,report,desc)
  }else {
   run,err=openVerifiedAuthSimilarityRun(f,report,desc)
  }""")
p.write_text(s[:i]+v+s[j:])
