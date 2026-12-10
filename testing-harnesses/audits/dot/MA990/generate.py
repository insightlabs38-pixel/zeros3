from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func exeUnitTable(');b=s.index('// exeLoad parses',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('var b []byte\n\tb = binary.AppendUvarint(b, uint64(len(units)))','''var b []byte
 if ma990Mode.Load()&2!=0 {
  // Reserve only the same canonical varint and hash bytes.
  num:=func(v uint64)int{return max(1,(bits.Len64(v)+6)/7)}
  capN:=num(uint64(len(units)));prev:=uint64(0)
  for _,u:=range units{capN+=4+num(u.va-prev);prev=u.va}
  b=make([]byte,0,capN)
 }
 b=binary.AppendUvarint(b,uint64(len(units)))''')
edit('''	if _, err := io.MultiWriter(f, digest).Write(append(data, ut...)); err != nil {
		return nil, err
	}''','''	w:=io.MultiWriter(f,digest)
 if ma990Mode.Load()&1!=0 {
  if _,err=w.Write(data);err!=nil{return nil,err}
  if _,err=w.Write(ut);err!=nil{return nil,err}
 }else if _,err=w.Write(append(data,ut...));err!=nil{return nil,err}''')
assert '"math/bits"' in s
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
