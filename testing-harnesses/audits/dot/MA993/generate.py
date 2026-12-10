from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func exeParseUnits(');b=s.index('// 16e6. Verified decoded-window cache',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('func exeParseUnits(b []byte) ([]exeUnit, map[uint32]uint64, error) {','''func exeParseUnits(b []byte)([]exeUnit,map[uint32]uint64,error){
 return exeParseUnitsKeep(b,true)
}
func exeParseUnitsKeep(b []byte,keepOrder bool)([]exeUnit,map[uint32]uint64,error){''')
edit('units := make([]exeUnit, 0, n)','var units []exeUnit\n if keepOrder{units=make([]exeUnit,0,n)}')
edit('units = append(units, exeUnit{va, h})','if keepOrder{units=append(units,exeUnit{va,h})}')
edit('t.hashes, t.units, err = exeParseUnits(ub)','t.hashes, t.units, err = exeParseUnitsKeep(ub,ma993Mode.Load()&1==0)')
edit('''	end := off + n
	copyRaw := func(a, b int64) error {''','''	end := off + n
 var scratch []byte
 reuse:=ma993Mode.Load()&2!=0
 copyRaw := func(a,b int64)error{''')
edit('buf := make([]byte, k)\n\t\t\tif err := repReadFullAt(body, buf, a);','''var buf []byte
 if reuse{
  if int64(cap(scratch))<k{scratch=make([]byte,k)}
  buf=scratch[:k]
 }else{buf=make([]byte,k)}
 if err := repReadFullAt(body, buf, a);''')
edit('''	r := t.regions[ri]
	if !r.code {''','''	r := t.regions[ri]
 var scratch []byte
 alloc:=func(n int64)[]byte{
  if ma993Mode.Load()&4==0{return make([]byte,n)}
  if int64(cap(scratch))<n{scratch=make([]byte,n)}
  return scratch[:n]
 }
 if !r.code {''')
edit('buf := make([]byte, whi-wlo)','buf:=alloc(whi-wlo)')
edit('buf := make([]byte, q-base)','buf:=alloc(q-base)')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
