package main

import (
    "bytes"
    "errors"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "os"
    "reflect"
    "strings"
    "testing"
    "time"
)

func ma3069Fixture(t *testing.T)(*Server,testSigner) {
    t.Helper()
    srv,sign:=newTestServerAndSigner(t)
    if err:=srv.store.CreateBucket("bkt");err!=nil {t.Fatal(err)}
    for i:=0;i<560;i++ {
        k:=fmt.Sprintf("x/%04d-%s",i,strings.Repeat("name",14))
        if _,err:=srv.store.PutObject("bkt",k,[]byte("payload"),"",nil);err!=nil {t.Fatal(err)}
    }
    if err:=srv.store.nsConsolidate(true);err!=nil {t.Fatal(err)}
    return srv,sign
}

func TestMA3069PinnedView(t *testing.T) {
    srv,_:=ma3069Fixture(t)
    s:=srv.store
    defer ma3069Mode.Store(0)
    want,err:=s.ListObjectsV2("bkt","x/","", "",900)
    if err!=nil || len(want.contents)!=560 {t.Fatalf("stock want %v %d",err,len(want.contents))}
    for _,mode:=range []uint32{0,1} {
        ma3069Mode.Store(mode)
        hook:=&ma3069ViewHook{make(chan struct{}),make(chan struct{})}
        result:=make(chan error,1)
        done:=make(chan struct{})
        unblocked:=false
        func() {
            defer func(){if !unblocked {close(hook.unblock)}; <-done}()
            ma3069Hook.Store(hook)
            go func(){
                defer close(done)
                pg,err:=s.ListObjectsV2("bkt","x/","","",900)
                if err==nil && !reflect.DeepEqual(want,pg) {err=fmt.Errorf("view mixed generations")}
                result<-err
            }()
            select {case <-hook.arrived:case <-time.After(10*time.Second): t.Fatal("did not reach capture barrier")}
            unlocked:=s.mu.TryLock()
            if unlocked {s.mu.Unlock()}
            if unlocked!=(mode==1) {t.Fatalf("mode %d lock availability %v",mode,unlocked)}
            if mode==1 {
                if _,err:=s.PutObject("bkt","x/after",[]byte("after"),"",nil);err!=nil {t.Fatal(err)}
                if err:=s.DeleteObject("bkt",want.contents[0].key);err!=nil {t.Fatal(err)}
                if err:=s.nsConsolidate(true);err!=nil {t.Fatal(err)}
            }
            close(hook.unblock);unblocked=true
            if err:=<-result;err!=nil {t.Fatal(err)}
        }()
    }
    got,err:=s.ListObjectsV2("bkt","x/","","",900)
    if err!=nil || len(got.contents)!=560 || got.contents[0].key==want.contents[0].key || got.contents[559].key!="x/after" {t.Fatalf("next view wasn't new: %v",err)}
    t.Log("MA3069 exact held/new generations despite durable publish and delete")
}

func TestMA3069SignedAndHold(t *testing.T) {
    srv,sign:=ma3069Fixture(t); s:=srv.store
    st:=httptest.NewServer(srv);defer st.Close()
    defer ma3069Mode.Store(0); defer ma3069Measured.Store(false)
    for _,p:=range []string{"/bkt?list-type=2&max-keys=77", "/bkt?list-type=2&max-keys=3&start-after=x%2f0400","/bkt?list-type=2&max-keys=0","/bkt?list-type=2&delimiter=%2F","/missing?list-type=2","/bkt?list-type=2&max-keys=-1"} {
        var stock []byte
        var status int
        for mode:=uint32(0);mode<3;mode++{
            ma3069Mode.Store(mode)
            resp:=doSignedRequest(t,st.Client(),st.URL,sign,http.MethodGet,p,nil,nil)
            body,err:=io.ReadAll(resp.Body); resp.Body.Close()
            if err!=nil {t.Fatal(err)}
            if mode==0 {stock,status=body,resp.StatusCode} else if !bytes.Equal(stock,body) || status!=resp.StatusCode {
                t.Fatalf("signed XML/status differs: %v mode=%d status=%d vs %d",p,mode,status,resp.StatusCode)
            }
        }
    }
    if _,err:=s.ListObjectsV2("missing","","","",5);!errors.Is(err,errNoSuchBucket){t.Fatal(err)}
    t.Log("MA3069 exact signed controls=18")
    if os.Getenv("MA3069_TIMING")!="1" {return}
    orders := [][3]uint32{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{2,1,0},{1,0,2}}
    for _,cold:=range []bool{false,true}{
        for rep,order:=range orders{
            for _,mode:=range order{
                if cold {s.ns.gen.cache=&nsPageCache{}} else {s.ns.gen.cache=newNSPageCache()}
                ma3069Mode.Store(mode)
                ma3069Measured.Store(true)
                ma3069HeldNanos.Store(0)
                before:=s.ns.gen.reads.Load()
                const n=600
                start:=time.Now()
                for i:=0;i<n;i++{
                    from:=fmt.Sprintf("x/%04d",i*73%550)
                    got,err:=s.ListObjectsV2("bkt","x/","",from,1)
                    if err!=nil || len(got.contents)!=1 {t.Fatalf("measurement page %+v %v",got,err)}
                }
                elapsed:=time.Since(start)
                t.Logf("MA3069_PAIR uncached=%v rep=%d mode=%d hold-ns=%d full-ns=%d page-reads=%d",cold,rep,mode,ma3069HeldNanos.Load()/n,elapsed.Nanoseconds()/n,s.ns.gen.reads.Load()-before)
            }
        }
    }
}
