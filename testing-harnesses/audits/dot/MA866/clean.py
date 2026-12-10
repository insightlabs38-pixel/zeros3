from pathlib import Path
s=Path("df63/zeros3.go").read_text()
i=s.index("func repSSDecodeRange(");j=s.index("// Port source:",i)
a=s[i:j]
p="\tif off < 0 || off > rec.Size {"
assert a.count(p)==1
a=a.replace(p,""" return repSSdecodeParsedRange(w,rec,get,off,n,lim)
}

func repSSdecodeParsedRange(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits)(repSSRangeStats,error) {
 var st repSSRangeStats
 lim=lim.norm()
"""+p,1)
s=s[:i]+a+s[j:]
i=s.index("func repSCsstRecipe(");j=s.index("// Port source:",i)
a=s[i:j]
sig="func repSCsstRecipe(c *repCall) ([]byte, error) {"
assert a.count(sig)==1
a=a.replace(sig,"""func repSCsstRecipe(c *repCall) ([]byte,error) {
 b,_,err:=repSCparseSSTRecipe(c)
 return b,err
}

// The decoded native recipe has already passed the same member and size
// checks. Keep it only for the current operation.
func repSCparseSSTRecipe(c *repCall)([]byte,*repSSRecipe,error) {""",1)
a=a.replace("return nil, ","return nil,nil, ").replace("return rec, nil","return rec, parsed, nil")
assert "return rec, parsed," in a
s=s[:i]+a+s[j:]
i=s.index("func repSCReadSSTRange(");j=s.index("// Structured policy",i)
a=s[i:j]
a=a.replace("rec, err := repSCsstRecipe(c)","_, parsed, err := repSCparseSSTRecipe(c)")
a=a.replace("repSSDecodeRange(&out, rec,","repSSdecodeParsedRange(&out, parsed,")
assert a.count("repSSdecodeParsedRange(&out, parsed,")==1
Path("ma866/source/zeros3.go").write_text(s[:i]+a+s[j:])
