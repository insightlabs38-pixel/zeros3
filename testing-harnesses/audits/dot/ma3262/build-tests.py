from pathlib import Path
import re
import sys
a,b,c,out=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("TestMA3248","TestMA3262").replace("BenchmarkMA3248","BenchmarkMA3262").replace("MA3248 exact mixed","MA3262 exact mixed")
s=s.replace("; ma3240Fast.Store(false)", "")
s=re.sub(r"(?m)^\s*(?:defer )?ma3240Fast\.Store\((?:true|false)\)\n","\n",s)
assert "ma3240Fast" not in s
assert s.count("ma3240Sink")==1
s=s.replace("ma3240Sink","ma3262Sink")
s=s.replace("func BenchmarkMA3262","var ma3262Sink reachabilityResult\n\nfunc BenchmarkMA3262",1)
out.write_text(s)
x=b.read_text(); fixture=x[x.index("func ma3240Fixture("):x.index("func TestMA3240ExactMultipartReach(")]
x=c.read_text(); fixture+=x[x.index("func ma3247Shape("):x.index("func TestMA3247PartSortExact(")]
out.with_name("audit_reach_inputs_test.go").write_text('package main\nimport ("context";"crypto/sha256";"fmt";"testing")\n'+fixture)
