package main
import ("fmt";"testing")
func TestLR78OracleCensus(t *testing.T) {
 rows:=pd126Data()
 var e pdEncoder
 for _,n:=range []int{0,1,4,7,15,24,64,192,768,4096}{
  seen,fixed,other,lt,dt,ct:=0,0,0,0,0,0
  for _,v:=range rows{
   if len(v)!=n{continue}
   out,ok:=e.Encode(nil,nil,v,n+1024)
   if !ok||len(out)==0{t.Fatal("unbounded control")}
   seen++
   if out[0]&7==3{fixed++}else{other++}
   nl,nd:=0,0
   for _,f:=range e.lf{if f>0{nl++}}
   for _,f:=range e.df{if f>0{nd++}}
   if nl>=2&&nl<=4{lt++}
   if nd>=2&&nd<=4{dt++}
   if len(e.scr.key)>=2&&len(e.scr.key)<=4{ct++}
  }
  fmt.Printf("ORACLE78\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",n,seen,fixed,other,lt,dt,ct)
 }
}
