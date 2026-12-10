from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma994/source/zeros3.go').read_text()
a=s.index('type exeTables struct {')
b=s.index('// 16e6. Verified decoded-window cache',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('type exeTables struct {','type exeTables struct {\n compact *exeCompactUnitTable')
edit('if va, ok := t.units[uint32(w)]; ok {','if va, ok := t.lookupUnit(uint32(w)); ok {')
edit('va, unit := t.units[v]','va, unit := t.lookupUnit(v)')
edit('''	if _, t.units, err = exeParseUnitsMode(ub, false); err != nil {
		return nil, nil, repCorrupt("executable unit table")
	}
	if c.env.Cache != nil {
		c.env.Cache.putDerived(c.ID, t, int64(len(t.units))*48+int64(len(t.except))*40+int64(len(tb))+1024)
	}''','''
 t.compact=exeCompactUnits(ub)
 var unitCount int
 if t.compact==nil{
  if _,t.units,err=exeParseUnitsMode(ub,false);err!=nil{return nil,nil,repCorrupt("executable unit table")}
  unitCount=len(t.units)
 }else{unitCount=t.compact.count}
 if c.env.Cache!=nil{c.env.Cache.putDerived(c.ID,t,int64(unitCount)*48+int64(len(t.except))*40+int64(len(tb))+1024)}
''')
before='// ---- representation (kind 15): table members'
i=r.index(before)
body='''// Most executable addresses are in one 4 GiB band. Use a full key and an
// exact address offset there; otherwise the ordinary map handles the input.
type exeCompactUnitRow struct{key,off uint32}
type exeCompactUnitTable struct{
 rows []exeCompactUnitRow
 base uint64
 count int
 zero uint32
 hasZero bool
}
const exeCompactUnitProbes=96

func exeCompactUnitSlot(key uint32,n int)int{
 key^=key>>16
 key*=0x7feb352d
 key^=key>>15
 key*=0x846ca68b
 key^=key>>16
 return int(uint64(key)*uint64(n)>>32)
}
func (t *exeTables) lookupUnit(key uint32)(uint64,bool){
 d:=t.compact
 if d==nil{v,ok:=t.units[key];return v,ok}
 if key==0{
  if d.hasZero{return d.base+uint64(d.zero),true}
  return 0,false
 }
 j:=exeCompactUnitSlot(key,len(d.rows))
 for range exeCompactUnitProbes{
  v:=d.rows[j]
  if v.key==key{return d.base+uint64(v.off),true}
  if v.key==0{return 0,false}
  j++
  if j==len(d.rows){j=0}
 }
 return 0,false
}

// A nil result delegates interpretation to the existing table parser. Do not
// retain an attempted table that failed validation or exceeded its probe cap.
func exeCompactUnits(b []byte)*exeCompactUnitTable{
 n,k:=binary.Uvarint(b)
 if k<=0||n<256||n>exeMaxUnits||n>uint64(len(b)){return nil}
 b=b[k:]
 d:=&exeCompactUnitTable{rows:make([]exeCompactUnitRow,(n*3+1)/2+1),count:int(n)}
 var va uint64
 for i:=range n{
  gap,k:=binary.Uvarint(b)
  if k<=0||len(b)<k+4||(i>0&&gap==0){return nil}
  va+=gap
  if i==0{d.base=va}
  if va<d.base||va-d.base>0xffffffff{return nil}
  off:=uint32(va-d.base)
  key:=binary.LittleEndian.Uint32(b[k:])
  b=b[k+4:]
  if key==0{
   if d.hasZero{return nil}
   d.zero,d.hasZero=off,true
   continue
  }
  j:=exeCompactUnitSlot(key,len(d.rows))
  inserted:=false
  for range exeCompactUnitProbes{
   if d.rows[j].key==key{return nil}
   if d.rows[j].key==0{d.rows[j]=exeCompactUnitRow{key,off};inserted=true;break}
   j++
   if j==len(d.rows){j=0}
  }
  if !inserted{return nil}
 }
 if len(b)!=0{return nil}
 return d
}

'''
r=r[:i]+body+r[i:]
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
