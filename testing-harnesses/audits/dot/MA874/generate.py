from pathlib import Path
s=Path("ma866/source/zeros3.go").read_text()
i=s.index("func repSSdecodeParsedRange("); j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("func repSSdecodeParsedRange(","var ma874Mode atomic.Bool\nvar ma874Fast atomic.Int64\nvar ma874Plain atomic.Int64\nfunc repSSdecodeParsedRange(",1)
a=a.replace("var st repSSRangeStats","var st repSSRangeStats\n fastEnabled:=ma874Mode.Load()\n var fastCount,plainCount int64\n defer func(){ma874Fast.Add(fastCount);ma874Plain.Add(plainCount)}()",1)
begin=a.index("\t\tpayload.Reset()")
end=a.index("\t\tlo, hi := ",begin)
stock=a[begin:end]
assert stock.endswith("\t\tb := payload.Bytes()\n")
stock=stock.replace("b := payload.Bytes()","b = payload.Bytes()")
extra="""var b []byte
 plainOwned:=bl.Trailer[0]==repSSCompNone && rec.Form!=repSSFormBlocks
 if plainOwned {plainCount++}
 if plainOwned && fastEnabled {
  if uint64(len(raw))!=bl.CSize {
   return st,repSScorrupt("block %d rebuilt to %d bytes, recipe says %d", bi,len(raw),bl.CSize)
  }
  bw.buf=append(bw.buf,bl.Trailer[:]...)
  b=bw.buf
  fastCount++
 }else{
"""
a=a[:begin]+extra+stock+"}\n"+a[end:]
s=s[:i]+a+s[j:]
Path("ma874/src/zeros3.go").write_text(s)
