from pathlib import Path
old=Path("ma3071/match_test.go").read_text()
start=old.index("func nativeBytes(")
end=old.index("type pair struct",start)
old=old[:start]+Path("ma3074/trial.inc").read_text()+'''
func stockControl(a []byte,b string) int { return nsCmpBS(a,b) }
var arms=[]struct{name string;call func([]byte,string)int}{
    {"stock",nsCmpBS},{"stockControl",stockControl},{"direct",directOrder},{"word",probeWord},{"gated",gatedWord},{"equalFirst",equalityFirst},
}
'''+old[end:]
old=old.replace('"bytes"','"cmp"\n    "encoding/binary"').replace("MA3071","MA3074")
assert old.count("rand.NewPCG(3071")==2
Path("ma3074/tmp/match_test.go").write_text(old)
