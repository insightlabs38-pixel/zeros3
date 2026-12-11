from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'lr505/src/zeros3.go').read_text().replace('lr505','ma1474')
a=t.index('func (st *packState) dictFor(')
b=t.index('\n// readNativeDict',a)
f=t[a:b]
x='''d, ok := packDicts.m[k]
		packDicts.Unlock()'''
assert f.count(x)==1
f=f.replace(x,'''d, ok := packDicts.m[k]
        if ok {ma1474NoteHit(k)}
		packDicts.Unlock()''',1)
x='''if len(packDicts.order) >= packDictCacheEntries {
				delete(packDicts.m, packDicts.order[0])
				packDicts.order = packDicts.order[1:]
			}
			packDicts.m[k], packDicts.order = d, append(packDicts.order, k)'''
assert f.count(x)==1
f=f.replace(x,'''if ma1474Admit(k) {
              packDicts.m[k],packDicts.order=d,append(packDicts.order,k)
            }''')
h='''
// Test-only policy state, accessed while packDicts is locked.
var ma1474Capacity=packDictCacheEntries
var ma1474Policy int
var ma1474Seen=map[packDictKey]bool{}
var ma1474Ghost []packDictKey
var ma1474Hand int
func ma1474NoteHit(k packDictKey){
 if ma1474Policy==2{ma1474Seen[k]=true;return}
 if ma1474Policy==1||ma1474Policy==3{
  i:=slices.Index(packDicts.order,k)
  if i>=0{copy(packDicts.order[i:],packDicts.order[i+1:]);packDicts.order[len(packDicts.order)-1]=k}
 }
}
func ma1474Admit(k packDictKey)bool{
 if len(packDicts.order)<ma1474Capacity{return true}
 if ma1474Policy==3{
  i:=slices.Index(ma1474Ghost,k)
  if i<0{
   if len(ma1474Ghost)==2*ma1474Capacity{ma1474Ghost=ma1474Ghost[1:]}
   ma1474Ghost=append(ma1474Ghost,k)
   return false
  }
  ma1474Ghost=slices.Delete(ma1474Ghost,i,i+1)
 }
 victim:=0
 if ma1474Policy==2{
  for{
   ma1474Hand%=len(packDicts.order)
   k:=packDicts.order[ma1474Hand]
   if !ma1474Seen[k]{victim=ma1474Hand;break}
   ma1474Seen[k]=false;ma1474Hand++
  }
 }
 dead:=packDicts.order[victim]
 delete(packDicts.m,dead)
 delete(ma1474Seen,dead)
 packDicts.order=slices.Delete(packDicts.order,victim,victim+1)
 return true
}

'''
(p/'src/zeros3.go').write_text(t[:a]+h+f+t[b:])
