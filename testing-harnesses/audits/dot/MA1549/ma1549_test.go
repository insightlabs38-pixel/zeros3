package main

import(
 "bytes"
 "context"
 "fmt"
 "sync"
 "testing"
)

func ma1549Warm(t testing.TB)(*remoteStore,[]byte){
 t.Helper()
 store:=newRemoteStore(remoteConfig{})
 data:=b4Body(1549,2<<20)
 store.seed("warm",int64(len(data)),0,data)
 if store.snapshot().CacheBytes<int64(len(data)){t.Fatal("seed must fit in the cache")}
 t.Cleanup(store.close)
 return store,data
}

func TestMA1549ExactCachedReads(t *testing.T){
 defer func(){ma1549Scratch=false}()
 for _,width:=range []int{4096,49152,131072}{
  base,body:=ma1549Warm(t)
  old:=base.snapshot()
  for a:=range 2 {
   ma1549Scratch=a==1
   r,data:=ma1549Warm(t)
   var wg sync.WaitGroup
   for worker:=range 8{
    wg.Add(1)
    go func(w int){
     defer wg.Done()
     out:=make([]byte,width)
     for i:=range 64{
      off:=(w*22981+i*31993)%(len(body)-width)
      e:=r.readAtCtx(context.Background(),"warm",int64(len(data)),out,int64(off),true)
      if e!=nil||!bytes.Equal(out,body[off:off+width]){
       t.Errorf("cached payload differs: %d/%d %v",off,width,e);return
      }
     }
    }(worker)
   }
   wg.Wait()
   now:=r.snapshot()
   expected:=int64(0)
   for worker:=range 8{for i:=range 64{off:=(worker*22981+i*31993)%(len(body)-width);expected+=(int64(off+width-1)/remotePageBytes-int64(off)/remotePageBytes+1)}}
   if now.Gets!=0||now.PageMisses!=old.PageMisses||now.PageHits!=expected {t.Fatal("hits, misses or remote access changed",width,now,expected)}
   t.Logf("MA1549 exact width=%d arm=%d asks=512 hit_pages=%d",width,a,expected)
  }
 }
}

func BenchmarkMA1549WarmRead(b *testing.B){
 for _,width:=range []int{4096,49152,131072}{
  for pair:=range 3{for j:=range 2{
   a:=(pair+j)%2
   b.Run(fmt.Sprintf("%d/%d/%d",width,pair,a),func(b *testing.B){
    ma1549Scratch=a==1;defer func(){ma1549Scratch=false}()
    r,data:=ma1549Warm(b)
    out:=make([]byte,width);ctx:=context.Background()
    b.ReportAllocs()
    count:=0
    for b.Loop(){
     off:=(count*15173)%(len(data)-width)
     if e:=r.readAtCtx(ctx,"warm",int64(len(data)),out,int64(off),true);e!=nil{b.Fatal(e)}
     count++
    }
   })
  }}
 }
}
