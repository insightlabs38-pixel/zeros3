from pathlib import Path
s=Path("ma879/source/zeros3.go").read_text()
i=s.index("func repSCReadSSTRange(");j=s.index("func repSCparseSSTRangeRecipe(",i);a=s[i:j]
a="""var ma884Mode atomic.Int32
var ma884Calls [3]atomic.Int64

"""+a
old='''	parsed, err := repSCparseSSTRangeRecipe(c)
	if err != nil {
		return nil, repSSRangeStats{}, err
	}
	var out bytes.Buffer
	st, err := repSSdecodeParsedRange(&out, parsed, func(id repSSID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredSSTLimits())
	return out.Bytes(), st, err'''
assert a.count(old)==1
a=a.replace(old,'''mode:=ma884Mode.Load()
 ma884Calls[mode].Add(1)
 var out bytes.Buffer
 get:=func(id repSSID)([]byte,error){return c.structuredGet(id)}
 var parsed *repSSRecipe
 var err error
 switch mode {
 case 0:
  raw,_,e:=repSCparseSSTRecipe(c)
  if e!=nil{return nil,repSSRangeStats{},e}
  st,e:=repSSDecodeRange(&out,raw,get,off,n,repStructuredSSTLimits())
  return out.Bytes(),st,e
 case 1:
  _,parsed,err=repSCparseSSTRecipe(c)
 case 2:
  parsed,err=repSCparseSSTRangeRecipe(c)
 }
 if err!=nil{return nil,repSSRangeStats{},err}
 st,err:=repSSdecodeParsedRange(&out,parsed,get,off,n,repStructuredSSTLimits())
 return out.Bytes(),st,err''',1)
s=s[:i]+a+s[j:]
Path("ma884/src/zeros3.go").write_text(s)
