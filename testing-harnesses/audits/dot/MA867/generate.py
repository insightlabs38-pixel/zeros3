from pathlib import Path
s=Path("df63/zeros3.go").read_text()
i=s.index("func repSSDecodeRange("); j=s.index("// Port source:",i)
a=s[i:j]
p="\tif off < 0 || off > rec.Size {"
assert a.count(p)==1
a=a.replace(p,""" return ma867DecodeSST(w,rec,get,off,n,lim)
}

func ma867DecodeSST(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits)(repSSRangeStats,error) {
 var st repSSRangeStats
 lim=lim.norm()
"""+p,1)
a0=a.index("\t// physical offsets of the blocks")
a1=a.index("\tcur := &repSScursor",a0)
base=a[a0:a1]
base=base.replace("first := sort.Search","first = sort.Search")
a=a[:a0]+""" var first int
 var start int64
 if off != 0 || ma867Mode.Load()&2==0 {
"""+base+""" start=starts[first]
 }
"""+a[a1:]
a=a.replace("pos := starts[first]","pos := start",1)
s=s[:i]+a+s[j:]
i=s.index("func repSCsstRecipe(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSCsstRecipe(c *repCall) ([]byte, error) {"
assert a.count(sig)==1
a=a.replace(sig,"""func repSCsstRecipe(c *repCall)([]byte,error) {
 b,_,e:=ma867PrepareSST(c)
 return b,e
}
var ma867Mode atomic.Int32
var ma867WholeCalls atomic.Int64
func ma867PrepareSST(c *repCall) ([]byte,*repSSRecipe,error) {""",1)
a=a.replace("return nil, ","return nil,nil, ").replace("return rec, nil","return rec, parsed, nil")
s=s[:i]+a+s[j:]
i=s.index("func (repSCsstDecoder) Decode(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("rec, err := repSCsstRecipe(c)","ma867WholeCalls.Add(1)\n rec,typed,err:=ma867PrepareSST(c)")
a=a.replace("return repSSDecode(c.W,", """if ma867Mode.Load()&1!=0 {
 _,e:=ma867DecodeSST(c.W,typed,func(id repSSID)([]byte,error){return c.structuredGet(id)},0,-1,repStructuredSSTLimits())
 return e
 }
 return repSSDecode(c.W,""")
assert "ma867DecodeSST(" in a
s=s[:i]+a+s[j:]
i=s.index("func repSCReadSSTRange(")
s=s[:i]+s[i:].replace("if n < 0 || n > 64<<20 {","ma867RangeCalls.Add(1)\n if n < 0 || n > 64<<20 {",1)
s=s.replace("var ma867WholeCalls atomic.Int64","var ma867WholeCalls atomic.Int64\nvar ma867RangeCalls atomic.Int64",1)
Path("ma867/src/zeros3.go").write_text(s)
