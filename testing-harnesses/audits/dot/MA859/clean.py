from pathlib import Path
s=Path("df63/zeros3.go").read_text()
i=s.index("func repSCparquetRecipe(");j=s.index("// Port source:",i)
a=s[i:j]
sig="func repSCparquetRecipe(c *repCall) ([]byte, error) {"
assert a.count(sig)==1
a=a.replace(sig,"""func repSCparquetRecipe(c *repCall) ([]byte, error) {
 raw,_,err := repSCparseParquetRecipe(c)
 return raw,err
}

// repSCparseParquetRecipe assembles and validates the existing native member
// table once. Its parsed view is private to this operation.
func repSCparseParquetRecipe(c *repCall) ([]byte,*repPQRecipe,error) {""",1)
a=a.replace("return nil, ","return nil, nil, ").replace("return rec, nil","return rec, parsed, nil")
s=s[:i]+a+s[j:]
i=s.index("func repSCParquetRangeTo(");j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("rec, err := repSCparquetRecipe(c)","_, parsed, err := repSCparseParquetRecipe(c)")
a=a.replace("repPQDecodeRange(w, rec,","repPQdecodeRange(w, parsed,")
assert a.count("repPQdecodeRange(w, parsed,")==1
Path("ma859/source/zeros3.go").write_text(s[:i]+a+s[j:])
