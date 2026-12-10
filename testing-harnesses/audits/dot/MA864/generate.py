from pathlib import Path
s=Path("ma854/source/zeros3.go").read_text()
i=s.index("func repSSDecodeRange("); j=s.index("// Port source:",i)
a=s[i:j]
p='''	if off < 0 || off > rec.Size {'''
assert a.count(p)==1
a=a.replace(p,""" return ma864DecodeSST(w,rec,get,off,n,lim)
}

func ma864DecodeSST(w io.Writer,rec *repSSRecipe,get repSSGetter,off,n int64,lim repSSLimits)(repSSRangeStats,error) {
 var st repSSRangeStats
 lim=lim.norm()
"""+p,1)
a0=a.index("\t// physical offsets of the blocks")
a1=a.index("\tcur := &repSScursor",a0)
a=a[:a0]+""" var first int
 var start,r0 int64
 direct:=ma864Mode.Load()&2!=0
 if direct {
  for first<len(rec.Blocks) {
   block:=rec.Blocks[first]
   next:=start+int64(block.CSize)+repSStrailerLen
   if next>off {break}
   start=next
   r0+=int64(block.Entries)
   first++
  }
 } else {
  starts := make([]int64,len(rec.Blocks)+1)
  for i:=range rec.Blocks { starts[i+1]=starts[i]+int64(rec.Blocks[i].CSize)+repSStrailerLen }
  first=sort.Search(len(rec.Blocks),func(i int)bool{return starts[i+1]>off})
  start=starts[first]
 }
"""+a[a1:]
a=a.replace("""		var r0 int64
		for i := 0; i < first; i++ {
			r0 += int64(rec.Blocks[i].Entries)
		}""","""		if !direct {
			for i := 0; i < first; i++ {
				r0 += int64(rec.Blocks[i].Entries)
			}
		}""",1)
a=a.replace("pos := starts[first]","pos := start",1)
assert a.count("ma864DecodeSST")==2 and "if !direct" in a and a.count("starts[first]")==1
s=s[:i]+a+s[j:]
i=s.index("func repSCsstRecipe(");j=s.index("// Port source:",i)
a=s[i:j]
sig="func repSCsstRecipe(c *repCall) ([]byte, error) {"
a=a.replace(sig,"""func repSCsstRecipe(c *repCall)([]byte,error) {
 b,_,e:=ma864PrepareSST(c)
 return b,e
}
var ma864Mode atomic.Int32
var ma864Calls atomic.Int64
func ma864PrepareSST(c *repCall) ([]byte,*repSSRecipe,error) {""",1)
a=a.replace("return nil, ","return nil,nil, ").replace("return rec, nil","return rec, parsed, nil")
assert "return rec, parsed," in a
s=s[:i]+a+s[j:]
i=s.index("func repSCReadSSTRange(");j=s.index("// Structured policy",i)
a=s[i:j]
a=a.replace("rec, err := repSCsstRecipe(c)", """ma864Calls.Add(1)
 rec,typed,err:=ma864PrepareSST(c)""",1)
old="st, err := repSSDecodeRange(&out, rec, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())"
a=a.replace(old,"""get:=func(id repSSID)([]byte,error){return c.structuredGet(id)}
 if ma864Mode.Load()&1!=0 {
  st,err:=ma864DecodeSST(&out,typed,get,off,n,repStructuredSSTLimits())
  return out.Bytes(),st,err
 }
 st,err:=repSSDecodeRange(&out,rec,get,off,n,repStructuredSSTLimits())""",1)
assert "ma864DecodeSST(&out,typed" in a
Path("ma864/src/zeros3.go").write_text(s[:i]+a+s[j:])
