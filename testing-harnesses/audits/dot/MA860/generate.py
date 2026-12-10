from pathlib import Path
s=Path("ma859/source/zeros3.go").read_text()
i=s.index("func repPQComponents(");j=s.index("// Port source:",i)
a=s[i:j]
h="\tfor ci := range rec.Cols {"
assert a.count(h)==1
a=a.replace(h,""" return ma860Components(rec,get,emit)
}

func ma860Components(rec *repPQRecipe,get repPQGetter,emit func(repPQID)) error {
	for ci := range rec.Cols {""",1)
s=s[:i]+a+s[j:]
i=s.index("func (repSCparquetDecoder) Decode(");j=s.index("// Port source:",i)
a=s[i:j].replace("rec, err := repSCparquetRecipe(c)", """raw,typed,err:=repSCparseParquetRecipe(c)""").replace("return repPQDecode(c.W, rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits())","""get:=func(id repPQID)([]byte,error){return c.structuredGet(id)}
 if ma860Mode.Load()!=0 {
  _,err:=repPQdecodeRange(c.W,typed,get,0,typed.Size,repStructuredParquetLimits())
  return err
 }
 return repPQDecode(c.W,raw,get,repStructuredParquetLimits())""")
assert "return err" in a and "ma860Mode.Load()" in a
s=s[:i]+"var ma860Mode atomic.Int32\n\n"+a+s[j:]
i=s.index("func (repSCparquetDecoder) Expand(");j=s.index("// Port source:",i)
a=s[i:j].replace("rec, err := repSCparquetRecipe(c)", """raw,typed,err:=repSCparseParquetRecipe(c)""").replace("return repPQComponents(rec, func(id repPQID) ([]byte, error) { return c.structuredGet(id) }, repStructuredParquetLimits(), func(id repPQID) { emit(id) })","""get:=func(id repPQID)([]byte,error){return c.structuredGet(id)}
 if ma860Mode.Load()!=0 {return ma860Components(typed,get,func(id repPQID){emit(id)})}
 return repPQComponents(raw,get,repStructuredParquetLimits(),func(id repPQID){emit(id)})""")
assert "ma860Components(typed" in a
Path("ma860/src/zeros3.go").write_text(s[:i]+a+s[j:])
