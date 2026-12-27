from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def cut(a,b):
 i=s.index(a);return s[i:s.index(b,i)]
t=cut("type hcLz4z3_hcState struct {","// HCSeqs returns")
t+=cut("func hcLz4z3_hcRun(","\nconst (\n\thcLz4z3_repUntested")
t+=cut("func hcLz4z3_hcOptSeqs(","// Linked-block predictors")
t+=cut("type hcLz4z3HCLinked struct {","func hcLz4z3_newLinker(")
for a,b in [("hcLz4z3_hcState","hcState2485"),("hcLz4z3_hcRun","hcRun2485"),("hcLz4z3_hcOptSeqs","hcOpt2485"),("hcLz4z3HCLinked","hcLinked2485")]:t=t.replace(a,b)
def one(a,b):
 global t
 assert t.count(a)==1,a
 t=t.replace(a,b)
one("type hcState2485 struct {","type hcState2485 struct {\n base int")
one("h.src[p:]","h.src[p-h.base:]")
for a in ["src[ip:]","src[lowLimit+longest-1:]","src[mp-lookBack+longest-1:]","src[cp:]"]:
 assert t.count(a)==1,a
 t=t.replace(a,a[:-2]+"-h.base:]")
assert t.count("src[mp:]")==2
t=t.replace("src[mp:]","src[mp-h.base:]")
for a in ["src[ip+back-1]","src[mp+back-1]"]:
 assert t.count(a)==2,a;t=t.replace(a,a[:-1]+"-h.base]")
assert t.count("hcLz4z3_count(src, ip+hcLz4z3_minMatch, mp+hcLz4z3_minMatch, highLimit)")==2
t=t.replace("hcLz4z3_count(src, ip+hcLz4z3_minMatch, mp+hcLz4z3_minMatch, highLimit)","hcLz4z3_count(src, ip+hcLz4z3_minMatch-h.base, mp+hcLz4z3_minMatch-h.base, highLimit-h.base)")
one("hcLz4z3_countPattern(src, ip+4, highLimit, pattern)","hcLz4z3_countPattern(src, ip+4-h.base, highLimit-h.base, pattern)")
one("hcLz4z3_countPattern(src, cp+4, highLimit, pattern)","hcLz4z3_countPattern(src, cp+4-h.base, highLimit-h.base, pattern)")
one("hcLz4z3_reverseCountPattern(src, cp, int(lowest-hcLz4z3_hcStart), pattern)","hcLz4z3_reverseCountPattern(src, cp-h.base, int(lowest-hcLz4z3_hcStart)-h.base, pattern)")
assert t.count("n := len(src)")==2;t=t.replace("n := len(src)","n := len(src)+h.base")
one("func (l *hcLinked2485) Next(content []byte, end int)","func (l *hcLinked2485) Next(content []byte, base,end int)")
one("\tstart := l.pos\n","\tstart := l.pos\n l.h.base=base\n")
assert t.count("content[:end]")==2;t=t.replace("content[:end]","content[:end-base]")
Path(sys.argv[2]).write_text('package main\nimport "encoding/binary"\n'+t)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
