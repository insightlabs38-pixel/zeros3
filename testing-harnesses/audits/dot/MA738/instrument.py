from pathlib import Path
a="func nsCmpBS(b []byte, s string) int {"
def region(s):
 i=s.index(a)
 return s[i:s.index("\nfunc ",i+len(a))]
p=Path("ma738/source/zeros3.go")
df=p.read_text()
word=Path("ma726/source/zeros3.go").read_text()
s=df.replace(region(df),region(word))
anchor='func (v *nsView[V]) next() bool {\n'
assert s.count(anchor)==1
s=s.replace(anchor,"var ma738OneBase bool\n\n"+anchor+'''	if ma738OneBase && v.base.t!=nil && len(v.layers)==1 && !v.layers[0].valid() {
		if v.base.err!=nil {
			v.err=v.base.err
			return false
		}
		if !v.base.ok { return false }
		v.key=append(v.key[:0],v.base.key...)
		v.from=-1
		v.payload=v.base.payload
		v.base.next()
		return true
	}
''')
p.write_text(s)
