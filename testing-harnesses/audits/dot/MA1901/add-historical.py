from pathlib import Path
import sys
src, historical=map(Path,sys.argv[1:3])
needle="func (s *Store) loadRepRoot("
after="// retireRepRoot"
s=src.read_text()
t=historical.read_text()
i=t.index(needle)
j=t.index(after,i)
alt=t[i:j].replace(needle,"func (s *Store) ma1901HistoricalLoad(")
i=s.index(needle)
j=s.index("\n",i)
s=s[:j]+"""
 if ma1901Mode>=4{return s.ma1901HistoricalLoad(manifestUUID)}
"""+s[j:]
i=s.index(after)
s=s[:i]+alt+s[i:]
src.write_text(s)
