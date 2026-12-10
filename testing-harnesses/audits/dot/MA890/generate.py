from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
a="""var ma890Enabled atomic.Bool
type ma890DiffStats struct {attempts,matched,failed,produced,prefix int64; low [5]int64}
var ma890Tally [4]ma890DiffStats

// Used by explicit diagnostic tests only; they construct one native table at a time.
func ma890Equal(which int,a,b []byte) bool {
 ok:=bytes.Equal(a,b)
 if !ma890Enabled.Load(){return ok}
 d:=&ma890Tally[which]
 d.attempts++
 if ok {d.matched++;return true}
 d.failed++
 d.produced+=int64(len(a))
 n:=min(len(a),len(b))
 i:=0
 for i<n && a[i]==b[i]{i++}
 d.prefix+=int64(i)
 for j,threshold:=range [5]int{16,32,64,128,256}{if i<threshold{d.low[j]++}}
 return false
}

"""+a
old="if f != nil && bytes.Equal(f(dec), rb.Payload) {"
assert a.count(old)==1
a=a.replace(old,"if f != nil && ma890Equal(p,f(dec), rb.Payload) {",1)
s=s[:i]+a+s[j:]
Path("ma890/src/zeros3.go").write_text(s)
