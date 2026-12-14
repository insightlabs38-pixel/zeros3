package main

import (
    "crypto/sha256"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "sync"
    "testing"
    "time"
    "os"
    "bufio"
)

func TestMA3079SignedFill(t *testing.T){
    srv,sign:=ma3069Fixture(t);s:=srv.store
    ts:=httptest.NewServer(srv);defer ts.Close();defer ma3079Probe.Store(nil);defer ma3069Mode.Store(0)
    const path="/bkt?list-type=2&prefix=x%2F&max-keys=1&start-after=x%2F0020"
    signed:=func() [32]byte{
        resp:=doSignedRequest(t,ts.Client(),ts.URL,sign,http.MethodGet,path,nil,nil)
        raw,err:=io.ReadAll(resp.Body);resp.Body.Close()
        if resp.StatusCode!=200||err!=nil{t.Errorf("signed: %d %v",resp.StatusCode,err)}
        return sha256.Sum256(raw)
    }
    want:=signed()
    exact:=0
    for _,delay:=range []time.Duration{0,2*time.Millisecond}{
        for rep:=0;rep<6;rep++{
            for j:=0;j<4;j++{
                arm:=(rep+j)%4
                g:=s.ns.gen;g.cache=newNSPageCache()
                c:=&ma3079Control{cache:g.cache,mode:arm,delay:delay}
                ma3079Probe.Store(c)
                mode:=uint32(0);if arm!=0{mode=1}
                ma3069Mode.Store(mode)
                const n=16
                var wg sync.WaitGroup
                start:=make(chan struct{})
                for range n {wg.Go(func(){<-start;if signed()!=want{t.Error("signed XML differed")}})}
                before:=time.Now();close(start);wg.Wait()
                dt:=time.Since(before)
                ma3079Probe.Store(nil)
                reads:=c.reads.Load()
                if arm!=1&&reads!=1{t.Fatalf("arm %d did not share page: %d reads",arm,reads)}
                exact+=n
                t.Logf("MA3079_SIGNED delay=%d rep=%d arm=%d reads=%d ns=%d",delay.Microseconds(),rep,arm,reads,dt.Nanoseconds())
            }
        }
    }
    t.Logf("MA3079 exact signed bursts=%d",exact)
}

func TestMA3079DistinctAndFailure(t *testing.T){
    f,err:=os.CreateTemp(t.TempDir(),"pages-");if err!=nil{t.Fatal(err)};defer f.Close()
    defer ma3079Probe.Store(nil)
    out:=&nsFileOut{bw:bufio.NewWriterSize(f,128*1024),h:sha256.New()}
    w:=&nsTableWriter{out:out}
    var payload [88]byte
    for i:=0;i<14400;i++{
        key:=fmt.Sprintf("bkt\x00doc/%09d",i)
        if err:=w.add([]byte(key),payload[:]);err!=nil{t.Fatal(err)}
    }
    if err:=w.flush();err!=nil{t.Fatal(err)}
    if err:=out.bw.Flush();err!=nil{t.Fatal(err)}
    if err:=f.Sync();err!=nil{t.Fatal(err)}
    g:=&nsGen{f:f,id:6871}
    tab:=&nsTable{g:g,dir:w.dir}
    var a,b=-1,-1
    index:=map[uint64]int{}
    for i:=0;i<tab.pages();i++ {
        stripe:=ma3079Stripe(nsPageKey{g.id,uint32(i),false})
        if j,ok:=index[stripe];ok{a,b=j,i;break}
        index[stripe]=i
    }
    if a<0{t.Fatal("fixture cannot identify two pages on one stripe")}
    var expected [2][32]byte
    pageIDs:=[]int{a,b}
    for n,i:=range pageIDs{
        raw,err:=tab.readPage(i,nil);if err!=nil{t.Fatal(err)}
        expected[n]=sha256.Sum256(raw)
    }
    for rep:=0;rep<8;rep++{
        for _,arm:=range []int{2+rep%2,3-rep%2}{
            g.cache=newNSPageCache()
            c:=&ma3079Control{cache:g.cache,mode:arm,delay:2*time.Millisecond}
            ma3079Probe.Store(c)
            var wg sync.WaitGroup
            gate:=make(chan struct{})
            for n,i:=range pageIDs {wg.Go(func(){
                <-gate
                raw,err:=tab.page(i)
                if err!=nil||sha256.Sum256(raw)!=expected[n]{t.Error("distinct page mismatch",err)}
            })}
            before:=time.Now();close(gate);wg.Wait()
            t.Logf("MA3079_DISTINCT arm=%d run=%d reads=%d ns=%d",arm,rep,c.reads.Load(),time.Since(before).Nanoseconds())
            if c.reads.Load()!=2{t.Fatal("did not read distinct pair")}
        }
    }
    for _,arm:=range []int{2,3}{
        g.cache=newNSPageCache()
        c:=&ma3079Control{cache:g.cache,mode:arm,delay:2*time.Millisecond}
        c.fail.Store(true)
        ma3079Probe.Store(c)
        var wg sync.WaitGroup
        gate:=make(chan struct{})
        errs:=make(chan error,4)
        for range 4{wg.Go(func(){
            <-gate
            raw,err:=tab.page(a)
            if err==nil&&sha256.Sum256(raw)!=expected[0]{t.Error("recovered page altered")}
            errs<-err
        })}
        close(gate);wg.Wait();close(errs)
        fails:=0
        for e:=range errs{if e!=nil{fails++}}
        if fails!=1{t.Fatalf("arm %d propagated one transient failure to %d callers",arm,fails)}
    }
    t.Log("MA3079 exact checked collisions and single failing leader")
}
