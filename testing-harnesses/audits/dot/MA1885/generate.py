"""Test-only cooperative yield after a bounded amount of Verify work."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func (s *Store) checkChunksProven(")
j=s.index("// remoteDeepStream:",i)
v=s[i:j]
needle="""bad = append(bad, chunkFailure{i, kind, detail})
				mu.Unlock()
			}"""
assert v.count(needle)==1
v=v.replace(needle,needle+"""
   if deep {ma1885Schedule(h,tbl.lens[i])}""")
s=s[:i]+v+s[j:]
i=s.index("func (s *Store) verifyWholeObjects(")
j=s.index("// 13b. Store locking",i)
v=s[i:j]
needle="streamed += int64(len(data))"
assert v.count(needle)==1
v=v.replace(needle,needle+"\n ma1885Schedule(h,int64(len(data)))")
s=s[:i]+v+s[j:]
i=s.index("type packHandles struct {")
s=s[:i]+s[i:].replace("type packHandles struct {","type packHandles struct {\n ma1885SinceYield int64",1)
i=s.index("func (s *Store) verifyWholeObjects(")
s=s[:i]+'''var ma1885Budget, _ = strconv.ParseInt(os.Getenv("MA1885_YIELD_BYTES"),10,64)
func ma1885Schedule(h *packHandles, used int64) {
 if ma1885Budget <= 0 {return}
 h.ma1885SinceYield+=used
 if h.ma1885SinceYield>=ma1885Budget {
  h.ma1885SinceYield=0
  runtime.Gosched()
 }
}

'''+s[i:]
p.write_text(s)
