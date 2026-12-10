from pathlib import Path
import re
base=Path("ma879/pristine/zeros3.go").read_text()
src=Path("ma895/src/zeros3.go").read_text()
a=src.index("type ma895Probe struct")
b=src.index("// Port source:",a)
go=src[a:b]
a=src.index("func repSNencodeCPPHash(");b=src.index("// Port source:",a)
cpp=src[a:b]
def remove_stats(s):
 s=re.sub(r"(?m)^var ma895(?:Mode atomic.Int32|ActiveBlocks atomic.Int64|GoEarly atomic.Int64|CPPEarly atomic.Int64)\n","",s)
 s=re.sub(r"(?m)^\s*ma895(?:GoEarly|CPPEarly)\.Add\(1\)\n","\n",s)
 for x,y in {"ma895Probe":"repSNPredictProbe","ma895GoBlock":"repSNencodeBlockExpected","ma895EncodeGo":"repSNencodeRefExpected","ma895CPPHash":"repSNencodeCPPHashExpected","ma895CPP":"repSNencodeCPPExpected"}.items():
  s=s.replace(x,y)
 assert "ma895" not in s
 return s
go=remove_stats(go);cpp=remove_stats(cpp)
i=base.index("func repSNencodeBlock(");j=base.index("// Port source:",i)
base=base[:i]+go+base[j:]
i=base.index("func repSNencodeCPPHash(");j=base.index("// Port source:",i)
base=base[:i]+cpp+base[j:]
i=src.index("func repSSEncode(");j=src.index("// Port source:",i);a=src[i:j]
old='''	modeMask := ma895Mode.Load()
	predSamples, predLate := 0, 0
	allowEarly := false'''
assert a.count(old)==1
a=a.replace(old,"var predictorWindow repSNPredictWindow",1)
i=a.index("mode := modeMask");j=a.index("for p, f := range",i)
a=a[:i]+a[j:]
i=a.index("if eligible && modeMask == 4 {");j=a.index("\n\t\t}",i)
a=a[:i]+"""if eligible {predictorWindow.observe(bl.Pred)}"""+a[j:]
a=a.replace("mode&1 != 0","predictorWindow.active").replace("mode&2 != 0","predictorWindow.active")
a=remove_stats(a)
gate="""// A table-local bounded history, not a file-format marker. The common first
// predictor is not charged frequent prefix checks unless later predictors
// dominate the prior eligible window.
type repSNPredictWindow struct { seen,late uint8; active bool }
func (w *repSNPredictWindow) observe(pred uint8) {
 w.seen++
 if pred==repSSPredCPP15 {w.late++}
 if w.seen==64 {
  w.active=w.late>=56
  w.seen,w.late=0,0
 }
}

"""
i=base.index("func repSSEncode(");j=base.index("// Port source:",i)
base=base[:i]+gate+a+base[j:]
assert "ma895" not in base and base.count("predictorWindow.active")==2
Path("ma898/source/zeros3.go").write_text(base)
