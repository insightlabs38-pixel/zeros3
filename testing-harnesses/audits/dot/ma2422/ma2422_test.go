package main

import (
 "maps"
 "testing"
)

func ma2422Reserved(s *Store) ma2419Roster {
 s.mu.Lock()
 defer s.mu.Unlock()
 // Live slices are immutable outside this mutex; no sparse-map keys are lost.
 total:=0
 for _,u:=range s.uploads {total+=len(u.parts)}
 out:=ma2419Roster{views:make([]ma2419View,0,len(s.uploads)),rows:make([]ma2419Row,0,total)}
 for _,u:=range s.uploads {
  lo:=len(out.rows)
  for n,p:=range u.parts {out.rows=append(out.rows,ma2419Row{n,p})}
  out.views=append(out.views,ma2419View{u.bucket,u.key,u.uploadID,lo,len(out.rows)})
 }
 return out
}

func TestMA2422ExactReservedRootView(t *testing.T){
 for _,fixture:=range [][3]int{{0,0,1},{65536,0,1},{16384,2,4981},{4,10000,1},{48,128,77}}{
  s:=ma2419Store(fixture[0],fixture[1],fixture[2])
  old,new:=ma2419Capture(s),ma2422Reserved(s)
  if len(old.views)!=len(new.views)||len(old.rows)!=len(new.rows)||cap(new.rows)!=len(new.rows){t.Fatal("count or reserve differs")}
  before:=make(map[string]map[int]*multipartPart,len(s.uploads))
  for _,u:=range s.uploads{before[u.uploadID]=maps.Clone(u.parts);delete(u.parts,1);delete(s.uploads,u.uploadID)}
  check:=func(r ma2419Roster){
   seen:=make(map[string]int,len(before))
   ma2419Visit(r,func(v ma2419View,n int,p *multipartPart){
    if before[v.id][n]!=p || n<=seen[v.id] {t.Fatal("ordered immutable rows differ",v.id,n)}
    seen[v.id]=n
   })
   for _,v:=range r.views {
    if len(before[v.id])!=v.hi-v.lo{t.Fatal("roster width differs",v.id)}
   }
  }
  check(old);check(new)
 }
}

func BenchmarkMA2422(b *testing.B){
 for _,r:=range []struct{name string;n,p,stride int}{{"tiny",8,2,19},{"empty",65536,0,1},{"narrow",16384,2,4291},{"wide",128,1024,1},{"sparse",128,128,77}} {
  s:=ma2419Store(r.n,r.p,r.stride)
  for _,visit:=range []bool{false,true}{
   lane:="capture";if visit {lane="visit"}
   for _,m:=range []string{"stock","append","reserve"}{
    b.Run(r.name+"/"+lane+"/"+m,func(b *testing.B){
     b.ReportAllocs()
     add:=func(_ ma2419View,n int,p *multipartPart){ma2419Sum+=p.size+int64(n)}
     for b.Loop(){
      switch m {
      case "stock":
       ma2419Old=s.snapshotUploads();if visit {ma2419OldVisit(ma2419Old,add)}
      case "append":
       ma2419New=ma2419Capture(s);if visit {ma2419Visit(ma2419New,add)}
      case "reserve":
       ma2419New=ma2422Reserved(s);if visit {ma2419Visit(ma2419New,add)}
      }
     }
     ma2419New=ma2419Roster{};ma2419Old=nil
    })
   }
  }
 }
}
