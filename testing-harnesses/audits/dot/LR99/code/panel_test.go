package main

import (
 "fmt"
 "maps"
 "runtime"
 "testing"
 "time"
)
type page99 struct {payload, first, next []byte; hist bool}
func TestLR99Panel(t *testing.T){
 type fn99 func([]byte,[]byte,[]byte,bool,[]string,*pageScratch159,map[string]int)(int,error)
 fns:=[]fn99{rowsBase99,rowsOrder99,rowsCarry99}
 for _,c:=range []struct{key string; n,b,h int}{{"short",50000,96,0},{"random",50000,96,5},{"long",42000,12,5},{"single",50000,1,0}}{
   g,verify,f,body:=genFixture159(t,c.n,c.b,c.h,c.key)
   if e:=verify();e!=nil{t.Fatal(e)}
   defer f.Close()
   var pages []page99
   a,b:=g.tables()
   for _,tb:=range []*nsTable{a,b}{
    for i:=0;i<tb.pages();i++{
      p,e:=tb.readPage(i,nil);if e!=nil{t.Fatal(e)}
      var n []byte
      if i+1<tb.pages(){n=tb.firstKey(i+1)}
      pages=append(pages,page99{p,tb.firstKey(i),n,tb.hist})
    }
   }
   for rep:=range 9{
     var sums [3]int
     var m [3]map[string]int
     for offset:=range 3{
       ix:=(rep+offset)%3
       var sc pageScratch159
       runtime.GC()
       var before,after runtime.MemStats
       runtime.ReadMemStats(&before)
       now:=time.Now()
       m[ix]=make(map[string]int)
       for _,p:=range pages{
        n,e:=fns[ix](p.payload,p.first,p.next,p.hist,g.strs,&sc,m[ix]);if e!=nil{t.Fatal(e)}
        sums[ix]+=n
       }
       elapsed:=time.Since(now)
       runtime.ReadMemStats(&after)
       fmt.Printf("LR99PAGE %s %d %d %d %d %d %d\n",c.key,rep,ix,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,sums[ix],len(pages))
     }
     for ix:=1;ix<3;ix++{if sums[ix]!=sums[0]||!maps.Equal(m[ix],m[0]){t.Fatal("count mismatch")}}
   }
   for rep:=range 9{
     for offset:=range 3{
       ix:=(rep+offset)%3
       mode99.Store(int32(ix))
       runtime.GC()
       var before,after runtime.MemStats
       runtime.ReadMemStats(&before)
       now:=time.Now()
       if e:=scanParallel159(g,f,body,64<<10,true);e!=nil{t.Fatal(e)}
       elapsed:=time.Since(now)
       runtime.ReadMemStats(&after)
       fmt.Printf("LR99PROOF %s %d %d %d %d\n",c.key,rep,ix,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
     }
   }
   mode99.Store(0)
 }
}
