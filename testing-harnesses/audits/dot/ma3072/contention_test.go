package main

import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "sort"
    "sync"
    "testing"
    "time"
)

func TestMA3072SignedMixed(t *testing.T){
    srv,sign:=ma3069Fixture(t)
    s:=srv.store
    if err:=s.CreateBucket("noise");err!=nil {t.Fatal(err)}
    ts:=httptest.NewServer(srv);defer ts.Close();defer ma3069Mode.Store(0)
    const listsPerClient=60
    const writers=28
    const clients=4
    pathFor:=func(i int) string {return fmt.Sprintf("/bkt?list-type=2&prefix=x%%2F&max-keys=9&start-after=x%%2F%04d",i*73%548)}
    var expected [listsPerClient][32]byte
    signed:=func(method,path string,body []byte)(int,[32]byte,error) {
        resp:=doSignedRequest(t,ts.Client(),ts.URL,sign,method,path,body,nil)
        got,err:=io.ReadAll(resp.Body);resp.Body.Close()
        return resp.StatusCode,sha256.Sum256(got),err
    }
    for i:=range expected {
        code,h,err:=signed(http.MethodGet,pathFor(i),nil)
        if code!=200 || err!=nil {t.Fatalf("baseline response failed: %d %v",code,err)}
        expected[i]=h
    }
    orders:=[6][3]uint32{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{2,1,0},{1,0,2}}
    limit:=len(orders)
    if os.Getenv("MA3072_TIME")!="1"{limit=1}
    var totalRead,totalWrite int
    for _,cold:=range []bool{false,true}{
        for rep,order:=range orders[:limit]{
            for _,arm:=range order{
                ma3069Mode.Store(arm)
                if cold {s.ns.gen.cache=&nsPageCache{}} else {s.ns.gen.cache=newNSPageCache()}
                startReads:=s.ns.gen.reads.Load()
                var delays [clients][]int64
                var writerDelays []int64
                var wg sync.WaitGroup
                goNow:=make(chan struct{})
                delivered:=make(chan struct{},clients)
                for client:=range clients {
                    wg.Go(func(){
                        delivered<-struct{}{}
                        <-goNow
                        for i:=range expected {
                            // Every mode issues the same varied cursor order in each client.
                            n:=(i+client*17)%len(expected)
                            start:=time.Now()
                            code,h,err:=signed(http.MethodGet,pathFor(n),nil)
                            dt:=time.Since(start).Nanoseconds()
                            if err!=nil || code!=200 || h!=expected[n]{t.Errorf("LIST differed arm=%d i=%d code=%d err=%v",arm,n,code,err)}
                            delays[client]=append(delays[client],dt)
                        }
                    })
                }
                wg.Go(func(){
                    <-goNow
                    for i:=0;i<writers;i++{
                        // Same request cadence and key length in all modes; no per-arm repeats.
                        path:=fmt.Sprintf("/noise/%t-%d-%d-%03d",cold,rep,arm,i)
                        start:=time.Now()
                        code,_,err:=signed(http.MethodPut,path,[]byte("durable diagnostic payload"))
                        dt:=time.Since(start).Nanoseconds()
                        if err!=nil || code!=200 {t.Errorf("PUT failed arm=%d code=%d err=%v",arm,code,err)}
                        writerDelays=append(writerDelays,dt)
                        time.Sleep(170*time.Microsecond)
                    }
                })
                for range clients {<-delivered}
                close(goNow)
                wg.Wait()
                oldest:=fmt.Sprintf("/noise/%t-%d-%d-%03d",cold,rep,arm,0)
                latest:=fmt.Sprintf("/noise/%t-%d-%d-%03d",cold,rep,arm,writers-1)
                want:=sha256.Sum256([]byte("durable diagnostic payload"))
                for _,path:=range []string{oldest,latest}{
                    code,h,err:=signed(http.MethodGet,path,nil)
                    if err!=nil || code!=200 || !bytes.Equal(h[:],want[:]){t.Fatal("PUT retention check failed",code,err)}
                }
                var reads []int64
                for _,v:=range delays {reads=append(reads,v...)}
                sort.Slice(reads,func(i,j int)bool{return reads[i]<reads[j]})
                sort.Slice(writerDelays,func(i,j int)bool{return writerDelays[i]<writerDelays[j]})
                pr:=func(v []int64,q int)int64{return v[(len(v)-1)*q/100]}
                totalRead+=len(reads);totalWrite+=len(writerDelays)
                t.Logf("MA3072_PAIR uncached=%t rep=%d arm=%d list-p50=%d list-p95=%d put-p50=%d put-p95=%d reads=%d",
                    cold,rep,arm,pr(reads,50),pr(reads,95),pr(writerDelays,50),pr(writerDelays,95),s.ns.gen.reads.Load()-startReads)
            }
        }
    }
    t.Logf("MA3072 exact concurrent signed lists=%d writes=%d",totalRead,totalWrite)
}
