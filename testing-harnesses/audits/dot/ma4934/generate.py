# Convert the untouched MA4912 exploratory precursor to a whole-store guard.
from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
assert s.count("statsViewMA4912.Load()&1 != 0")==1 and s.count("statsViewMA4912.Load()&2 != 0")==1
for flag in (1,2): s=s.replace(f"statsViewMA4912.Load()&{flag} != 0",'sel.bucket == ""',1)
s=s.replace("var statsViewMA4912 atomic.Int64\n\n","")
s=s.replace("statsCurrentBucketsMA4912","statsCurrentBuckets").replace("statsHistoryTotalsMA4912","statsWholeHistoryTotals")
needle="func (s *Store) statsWholeHistoryTotals(sel statsScope)"
assert s.count(needle)==1
s=s.replace(needle,"func (s *Store) statsWholeHistoryTotals()")
s=s.replace("s.statsWholeHistoryTotals(sel)","s.statsWholeHistoryTotals()")
a=s.index("func (s *Store) statsWholeHistoryTotals")
b=s.index("\n}\n",a)+3
m=s[a:b]
old='''        bucket,key,_:=bytes.Cut(v.key, []byte{0})
        if !sel.matches(string(bucket),string(key)){continue}
'''
assert m.count(old)==1
s=s[:a]+m.replace(old,"")+s[b:]
a=s.index("// Same captured namespace, value validation, iteration")
m=s[a:];s=s[:a].rstrip()+"\n"
assert not "func " in m.split("func (s *Store) statsWholeHistoryTotals")[1].split("\n}\n")[1]
dest=s.index("func (s *Store) computeStats")
# Put the helpers before computeStats' doc comment, not between doc and its function.
dest=s.rindex("// computeStats performs",0,dest)
q.write_text(s[:dest]+m.strip()+"\n\n"+s[dest:])
