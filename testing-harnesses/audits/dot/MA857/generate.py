from pathlib import Path
s=Path("ma854/source/zeros3.go").read_text()
i=s.index("func repSCparquetRecipe(")
j=s.index("// Port source:",i)
slice=s[i:j]
sig="func repSCparquetRecipe(c *repCall) ([]byte, error) {"
assert sig in slice
a=slice.replace(sig,"""func repSCparquetRecipe(c *repCall) ([]byte, error) {
 raw,_,err:=ma857PrepareParquet(c)
 return raw,err
}

var ma857Mode atomic.Int32
var ma857Calls atomic.Int64

func ma857PrepareParquet(c *repCall) ([]byte,*repPQRecipe,error) {""",1)
a=a.replace("return nil, ","return nil, nil, ")
old="rec := append([]byte(nil), c.Rep.Recipe...)"
a=a.replace(old,"""var rec []byte
 if ma857Mode.Load()&1 != 0 {
  rec = append(make([]byte,0,len(c.Rep.Recipe)+32*len(c.Rep.Members)),c.Rep.Recipe...)
 } else {
  rec = append([]byte(nil), c.Rep.Recipe...)
 }""",1).replace("return rec, nil","return rec, parsed, nil")
# Do not change the wrapper's two-value return.
assert "return raw,err" in a and "return rec, parsed, nil" in a
s=s[:i]+a+s[j:]
i=s.index("func repSCParquetRangeTo(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("rec, err := repSCparquetRecipe(c)","ma857Calls.Add(1)\n rec, parsed, err := ma857PrepareParquet(c)",1)
a=a.replace("return repPQDecodeRange(w, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, off, n, repStructuredParquetLimits())","""get:=func(id repPQID)([]byte,error){return c.structuredGet(id)}
 if ma857Mode.Load()&2 != 0 {return repPQdecodeRange(w,parsed,get,off,n,repStructuredParquetLimits())}
 return repPQDecodeRange(w,rec,get,off,n,repStructuredParquetLimits())""",1)
assert "return repPQdecodeRange(w,parsed" in a
Path("ma857/src/zeros3.go").write_text(s[:i]+a+s[j:])
