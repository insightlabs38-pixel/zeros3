from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func unmarshalCAR(');b=s.index('type repCARDecoder',a)
f=s[a:b]
for old,new in [('var tbl []tableEntry', '''var tbl []tableEntry
 // Bound private capacity by both the maximum hint and the minimum encoded row size.
 if n >= 2048 {
  tbl = make([]tableEntry, 0, int(min(n, uint64((len(b)-p)/33), uint64(32768))))
 }'''),('for i := uint64(0); i < n; i++ {\n\t\tvar r carRef','''if n >= 2048 {
  rep.refs = make([]carRef, 0, int(min(n, uint64((len(b)-p)/2), uint64(32768))))
 }
 for i := uint64(0); i < n; i++ {
  var r carRef''')]:
 assert f.count(old)==1
 f=f.replace(old,new,1)
(p/'source/zeros3.go').write_text(s[:a]+f+s[b:])
