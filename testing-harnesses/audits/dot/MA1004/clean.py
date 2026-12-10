from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func exeUniqueUnits(')
b=s.index('func exeRIPForm(',a)
r=s[a:b]
stop=r.index('// exePclntab finds')
oracle=r[:stop].replace('func exeUniqueUnits(', 'func ma1004StockUnits(',1)
(p/'source'/'ma1004_oracle_test.go').write_text('package main\n\nimport ("cmp";"slices")\n\n'+oracle)
r='''func exeUniqueUnits(us []exeUnit) []exeUnit {
 slices.SortFunc(us,func(a,b exeUnit)int{
  if order:=cmp.Compare(a.va,b.va);order!=0 {return order}
  return cmp.Compare(a.hash,b.hash)
 })
 us=slices.Compact(us)

 // Identical address/hash pairs are gone, so a repeated hash names
 // distinct addresses. Saturate at two; the precise count is not needed.
 counts:=map[uint32]uint8{}
 for _,u:=range us {
  if count:=counts[u.hash];count<2{counts[u.hash]=count+1}
 }
 var lastVA uint64
 var haveVA bool
 return slices.DeleteFunc(us, func(u exeUnit)bool{
  if counts[u.hash]>1 || (haveVA&&lastVA==u.va){return true}
  lastVA,haveVA=u.va,true
  return false
 })
}

'''+r[stop:]
for old in ['\tseen := map[uint32]int{}\n','\t\tseen[h]++\n','\t_ = seen\n']:
 assert r.count(old)==1,old
 r=r.replace(old,'')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
