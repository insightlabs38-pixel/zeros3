from pathlib import Path
s=Path("ma893/src/zeros3.go").read_text().replace("ma893","ma895")
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
old="lz4an := &hcLz4z3Analyzer"
assert a.count(old)==1
a=a.replace(old,"modeMask:=ma895Mode.Load()\n predSamples,predLate:=0,0\n allowEarly:=false\n "+old,1)
old="if !opt.NoPredict && len(dec) <= repSNMaxPredict {"
assert a.count(old)==1
a=a.replace(old,"""eligible:=!opt.NoPredict && len(dec)<=repSNMaxPredict
 if eligible {
  mode:=modeMask
  if modeMask==4 {
   mode=0
   if allowEarly {mode=3}
  }
  if mode!=0 {ma895ActiveBlocks.Add(1)}
""",1)
assert a.count("mode := ma895Mode.Load()")==1
a=a.replace("mode := ma895Mode.Load()","",1)
old="st.PredBlocks[bl.Pred]++"
assert a.count(old)==1
a=a.replace(old,old+"""
  if eligible && modeMask==4 {
   predSamples++
   if bl.Pred==repSSPredCPP15 {predLate++}
   if predSamples==64 {
    allowEarly=predLate>=56
    predSamples,predLate=0,0
   }
  }""",1)
s=s[:i]+a+s[j:]
s=s.replace("var ma895Mode atomic.Int32","var ma895Mode atomic.Int32\nvar ma895ActiveBlocks atomic.Int64",1)
Path("ma895/src/zeros3.go").write_text(s)
