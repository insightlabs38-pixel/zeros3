from pathlib import Path
s=Path("ma859/source/zeros3.go").read_text()
i=s.index("func repPQComponents(");j=s.index("// Port source:",i)
a=s[i:j]
assert a.count("\tfor ci := range rec.Cols {")==1
a=a.replace("\tfor ci := range rec.Cols {",""" return repPQcomponentsParsed(rec,get,emit)
}

func repPQcomponentsParsed(rec *repPQRecipe,get repPQGetter,emit func(repPQID)) error {
	for ci := range rec.Cols {""",1)
s=s[:i]+a+s[j:]
i=s.index("func (repSCparquetDecoder) Expand(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("rec, err := repSCparquetRecipe(c)","_, rec, err := repSCparseParquetRecipe(c)")
a=a.replace("return repPQComponents(rec,","return repPQcomponentsParsed(rec,").replace("}, repStructuredParquetLimits(), func(id repPQID)","}, func(id repPQID)")
assert "return repPQcomponentsParsed(rec," in a and "repStructuredParquetLimits()" not in a
Path("ma863/source/zeros3.go").write_text(s[:i]+a+s[j:])
