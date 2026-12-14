package main

import (
    "bytes"
    "crypto/sha256"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "sort"
    "sync"
    "testing"
    "time"
)

func TestMA3077ColdBursts(t *testing.T){
    srv,sign:=ma3069Fixture(t);s:=srv.store
    ts:=httptest.NewServer(srv);defer ts.Close();defer ma3069Mode.Store(0);defer ma3077Gate.Store(nil)
    tr:=http.DefaultTransport.(*http.Transport).Clone()
    tr.MaxIdleConnsPerHost=24
    cli:=&http.Client{Transport:tr}
    defer tr.CloseIdleConnections()
    const path="/bkt?list-type=2&prefix=x%2F&max-keys=1&start-after=x%2F0020"
    signed:=func()(int,[32]byte,error){
        resp:=doSignedRequest(t,cli,ts.URL,sign,http.MethodGet,path,nil,nil)
        raw,err:=io.ReadAll(resp.Body);resp.Body.Close()
        return resp.StatusCode,sha256.Sum256(raw),err
    }
    code,want,err:=signed()
    if code!=200 || err!=nil{t.Fatal("stock",code,err)}
    generation:=s.ns.gen
    page:=s.ns.obj.pageFor(nsKey("bkt","x/0020"))
    expectedReads:=0
    total:=0
    order:=[6][3]uint32{{0,1,2},{1,2,0},{2,0,1},{0,2,1},{2,1,0},{1,0,2}}
    repeats:=len(order)
    if os.Getenv("MA3077_TIMING")!="1"{repeats=1}
    for _,delay:=range []time.Duration{0,2*time.Millisecond}{
        for _,k:=range []int{1,4,16}{
            for rep,arms:=range order[:repeats] {
                for _,mode:=range arms{
                    var wg sync.WaitGroup
                    // Warm the HTTP path for each arm. Then keep connections
                    // and reset only the namespace page cache for this lane.
                    for range k{
                        wg.Go(func(){c,h,e:=signed();if c!=200||!bytes.Equal(h[:],want[:])||e!=nil{t.Error("warm mismatch",c,e)}})
                    }
                    wg.Wait()
                    generation.cache=newNSPageCache()
                    before:=generation.reads.Load()
                    arm:=uint32(0);if mode!=0 {arm=1}
                    ma3069Mode.Store(arm)
                    ma3077Gate.Store(&ma3077PageGate{gen:generation,page:page,delay:delay,fence:mode==2})
                    release:=make(chan struct{})
                    times:=make([]int64,k)
                    for i:=range times {
                        wg.Go(func(){
                            <-release;start:=time.Now()
                            c,h,e:=signed()
                            times[i]=time.Since(start).Nanoseconds()
                            if c!=200||h!=want||e!=nil{t.Error("cold mismatch",c,e)}
                        })
                    }
                    close(release)
                    wg.Wait()
                    ma3077Gate.Store(nil)
                    total+=k
                    reads:=int(generation.reads.Load()-before)
                    if mode==0&&k==1{
                        if expectedReads!=0&&reads!=expectedReads{t.Errorf("control read count moved: %d vs %d",reads,expectedReads)}
                        expectedReads=reads
                    }
                    sort.Slice(times,func(i,j int)bool{return times[i]<times[j]})
                    t.Logf("MA3077_PAIR delay=%d fanout=%d rep=%d arm=%d checked-reads=%d p50=%d p95=%d",
                       delay.Microseconds(),k,rep,mode,reads,times[(k-1)/2],times[(k-1)*95/100])
                }
            }
        }
    }
    t.Logf("MA3077 exact cold signed pages=%d stock solo reads=%d",total,expectedReads)
}
