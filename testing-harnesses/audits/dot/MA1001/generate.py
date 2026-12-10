from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma998/source/zeros3.go').read_text()
a=s.index('func exeUniqueUnits(')
b=s.index('// exeLoad parses',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('''	slices.SortFunc(us, func(a, b exeUnit) int { return cmp.Or(cmp.Compare(a.va, b.va), cmp.Compare(a.hash, b.hash)) })
	us = slices.Compact(us)
	at := map[uint32]uint64{}
	bad := map[uint32]bool{}
	byVA := map[uint64]bool{}
	for _, u := range us {
		if v, ok := at[u.hash]; ok && v != u.va {
			bad[u.hash] = true
		}
		at[u.hash] = u.va
	}
	return slices.DeleteFunc(us, func(u exeUnit) bool {
		if bad[u.hash] || byVA[u.va] {
			return true // a second name at one address keeps the first only
		}
		byVA[u.va] = true
		return false
	})''','''
 mode:=ma1001Mode.Load()
 if mode&8==0{
  slices.SortFunc(us,func(a,b exeUnit)int{return cmp.Or(cmp.Compare(a.va,b.va),cmp.Compare(a.hash,b.hash))})
 }else{
  slices.SortFunc(us,func(a,b exeUnit)int{if x:=cmp.Compare(a.va,b.va);x!=0{return x};return cmp.Compare(a.hash,b.hash)})
 }
 us=slices.Compact(us)
 var bad map[uint32]bool
 var count map[uint32]uint8
 if mode&4!=0{
  count=map[uint32]uint8{}
  for _,u:=range us{if count[u.hash]<2{count[u.hash]++}}
 }else{
  at:=map[uint32]uint64{}
  bad=map[uint32]bool{}
  for _,u:=range us{if v,ok:=at[u.hash];ok&&v!=u.va{bad[u.hash]=true};at[u.hash]=u.va}
 }
 var byVA map[uint64]bool
 if mode&2==0{byVA=map[uint64]bool{}}
 var last uint64
 var have bool
 return slices.DeleteFunc(us,func(u exeUnit)bool{
  if mode&4!=0 {
   if count[u.hash]>1{return true}
  }else if bad[u.hash]{return true}
  if mode&2!=0{
   if have&&last==u.va{return true}
   last,have=u.va,true
  }else{
   if byVA[u.va]{return true}
   byVA[u.va]=true
  }
  return false
 })''')
edit('seen := map[uint32]int{}','var seen map[uint32]int\n if ma1001Mode.Load()&1==0{seen=map[uint32]int{}}')
edit('seen[h]++','if seen!=nil{seen[h]++}')
edit('''	if _, err := io.MultiWriter(f, digest).Write(append(data, ut...)); err != nil {
		return nil, err
	}''','''
 w:=io.MultiWriter(f,digest)
 if _,err=w.Write(data);err!=nil{return nil,err}
 if _,err=w.Write(ut);err!=nil{return nil,err}''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
