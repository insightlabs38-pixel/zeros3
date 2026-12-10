from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma907/source/zeros3.go').read_text()
a=s.index('func unmarshalCAR(')
b=s.index('// block returns a ref',a)
r=s[a:b]
def f(old,new):
 global r
 assert r.count(old)==1,old
 r=r.replace(old,new,1)
f('var tbl []tableEntry','''var tbl []tableEntry
 mode := ma914Mode.Load()
 if mode&2 != 0 && n>=2048 {
  tbl=make([]tableEntry,0,int(min(n,uint64((len(b)-p)/33),uint64(32768))))
 }''')
f('''s, err := take(32)
		if err != nil {
			return nil, err
		}''','''var t tableEntry
  if mode&1!=0 {
   if len(b)-p<32{return nil,carMalformed("recipe truncated")}
   copy(t.sum[:],b[p:p+32]);p+=32
  }else{
   d,err:=take(32)
   if err!=nil{return nil,err}
   copy(t.sum[:],d)
  }''')
f('''var t tableEntry
		copy(t.sum[:], s)
		t.ln = int64(l)''','t.ln = int64(l)')
f('''for i := uint64(0); i < n; i++ {
		var r carRef''','''if mode&2 != 0 && n>=2048 {
  rep.refs=make([]carRef,0,int(min(n,uint64((len(b)-p)/2),uint64(32768))))
 }
 for i := uint64(0); i < n; i++ {
  var r carRef''')
f('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma914Cold.Load() {')
s=s[:a]+r+s[b:]
a=s.index('func (rep *carRep) buildDerivedIndex() []byte {')
b=s.index('\n',a)
s=s[:b]+'\n ma914Indexes.Add(1)'+s[b:]
(p/'src/zeros3.go').write_text(s)
