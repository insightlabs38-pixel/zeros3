package main

import (
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "sync"
    "testing"
)

func TestMA3088CacheBound(t *testing.T){
    for _,k:=range []struct{v string;miB int;compact bool}{{"",32,false},{"invalid",32,false},{"-1",32,false},{"0",0,false},{"1",1,true},{"2",2,false},{"4",4,false},{"32",32,false}}{
       t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB",k.v)
       c:=newNSPageCache()
       if c.compact!=k.compact{t.Fatal("wrong compact guard",k.v)}
       n:=len(c.shards);if c.compact{n=4}
       if int64(n)*c.limit!=int64(k.miB)<<20{t.Fatal("cache charge changed",k.v)}
       if k.compact{
          for gen:=uint64(1);gen<25;gen++{
              for _,hist:=range []bool{false,true}{
                  for first:=uint32(0);first<96;first+=4{
                      seen:=map[*nsPageShard]bool{}
                      for i:=first;i<first+4;i++{seen[c.shard(nsPageKey{gen,i,hist})]=true}
                      if len(seen)!=4{t.Fatal("failed block permutation",gen,first)}
                  }
              }
          }
       }
    }
    t.Log("MA3088 exact default and explicit cache charge")
}

func TestMA3088SignedSmallCache(t *testing.T){
    srv,sign:=newTestServerAndSigner(t);s:=srv.store
    if err:=s.CreateBucket("bkt");err!=nil{t.Fatal(err)}
    for i:=0;i<4200;i++{
        if _,err:=s.PutObject("bkt",fmt.Sprintf("x/%05d",i),[]byte("small exact object"),"",nil);err!=nil{t.Fatal(err)}
    }
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    g,tab:=s.ns.gen,s.ns.obj
    if tab.pages()<16{t.Fatalf("fixture only %d real pages",tab.pages())}
    ts:=httptest.NewServer(srv);defer ts.Close()
    t.Setenv("ZEROS3_NS_PAGE_CACHE_MIB","1")
    cases:=make([]string,16)
    for i:=range cases{cases[i]="/bkt/"+string(tab.firstKey(i)[len("bkt\x00"):])}
    get:=func(i int)string{
       res:=doSignedRequest(t,ts.Client(),ts.URL,sign,http.MethodHead,cases[i],nil,nil)
       defer res.Body.Close()
       if _,e:=io.Copy(io.Discard,res.Body);e!=nil||res.StatusCode!=200{t.Errorf("signed lookup %d failed: %d %v",i,res.StatusCode,e)}
       return res.Header.Get("ETag")+"/"+res.Header.Get("Content-Length")
    }
    ref:=make([]string,len(cases))
    var checked [2]int64
    for mode:=range checked{
       if mode==0{g.cache=&nsPageCache{limit:1<<16}}else{g.cache=newNSPageCache()}
       for i:=range cases{
          rsp:=get(i)
          if mode==0{ref[i]=rsp}else if rsp!=ref[i]{t.Fatal("warm heads differed")}
       }
       start:=g.reads.Load()
       var wg sync.WaitGroup
       for j:=range 8{
          wg.Go(func(){
             for i:=0;i<32;i++{
                 p:=(i*11+j)%len(cases)
                 if get(p)!=ref[p]{t.Error("signed HEAD changed")}
             }
          })
       }
       wg.Wait()
       checked[mode]=g.reads.Load()-start
       var charge int64
       for i:=range g.cache.shards{charge+=g.cache.shards[i].bytes}
       if charge>1<<20{t.Fatal("explicit small cache exceeded total charge",charge)}
    }
    if checked[0]<=0||checked[1]!=0{t.Fatalf("cluster did not separate actual warmer reads: %v",checked)}
    t.Logf("MA3088 exact concurrent signed reads=512; warmed checked page reads=%d -> %d",checked[0],checked[1])
}
