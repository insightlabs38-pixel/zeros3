package main

import (
    "crypto/sha256"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "net/url"
    "os"
    "sort"
    "strings"
    "sync"
    "testing"
    "time"
)

type ma3082Request struct{ method,path string }
func TestMA3082Reads(t *testing.T){
    srv,sign:=newTestServerAndSigner(t)
    s:=srv.store
    if err:=s.CreateBucket("bkt");err!=nil{t.Fatal(err)}
    for i:=0;i<10300;i++{
        k:=fmt.Sprintf("ns/%03d/%04d/%s/file",i/100,i,strings.Repeat("x",82))
        if _,err:=s.PutObject("bkt",k,[]byte("identical small payload"),"application/octet-stream",nil);err!=nil{t.Fatal(err)}
    }
    if err:=s.nsConsolidate(true);err!=nil{t.Fatal(err)}
    if s.ns.obj.pages()<32 {t.Fatalf("need real pages, got %d",s.ns.obj.pages())}
    ts:=httptest.NewServer(srv);defer ts.Close();defer ma3080Count.Store(16)
    tr:=http.DefaultTransport.(*http.Transport).Clone()
    tr.MaxIdleConnsPerHost=24
    cli:=&http.Client{Transport:tr};defer tr.CloseIdleConnections()
    fetch:=func(req ma3082Request)([32]byte,error){
        resp:=doSignedRequest(t,cli,ts.URL,sign,req.method,req.path,nil,nil)
        body,err:=io.ReadAll(resp.Body);resp.Body.Close()
        if err!=nil{return [32]byte{},err}
        if resp.StatusCode!=200{return [32]byte{},fmt.Errorf("unexpected status %d",resp.StatusCode)}
        h:=sha256.New()
        _,_=h.Write([]byte(resp.Header.Get("ETag")+"\x00"+resp.Header.Get("Content-Length")+"\x00"))
        _,_=h.Write(body)
        var sum [32]byte;copy(sum[:],h.Sum(nil));return sum,nil
    }
    expected:=map[ma3082Request][32]byte{}
    shapes:=map[string][]ma3082Request{}
    tab:=s.ns.obj
    for _,shape:=range []string{"clustered-head","stride-head","clustered-list","stride-list"}{
        var reqs []ma3082Request
        for i:=0;i<20;i++{
            id:=i
            if strings.HasPrefix(shape,"stride"){id=(i*17)%tab.pages()}
            key:=string(tab.firstKey(id)[len("bkt\x00"):])
            r:=ma3082Request{http.MethodHead,"/bkt/"+url.PathEscape(key)}
            if strings.HasSuffix(shape,"-list"){r=ma3082Request{http.MethodGet,"/bkt?list-type=2&prefix=ns%2F&max-keys=2&start-after="+url.QueryEscape(key)}}
            if _,ok:=expected[r];!ok{
                sum,e:=fetch(r);if e!=nil{t.Fatal(e)};expected[r]=sum
            }
            reqs=append(reqs,r)
        }
        shapes[shape]=reqs
    }
    orders:=[5][5]uint32{{0,1,2,3,4},{4,3,1,0,2},{2,4,0,1,3},{3,0,4,2,1},{1,2,3,4,0}}
    reps:=len(orders)
    if os.Getenv("MA3082_TIMING")!="1"{reps=1}
    exact:=0
    for _,shape:=range []string{"clustered-head","stride-head","clustered-list","stride-list"} {
        reqs:=shapes[shape]
        for _,clients:=range []int{1,12}{
            for rep,order:=range orders[:reps] {
                for _,arm:=range order{
                    count:=[]uint32{16,4,2,1,16}[arm]
                    ma3080Count.Store(count)
                    g:=s.ns.gen
                    g.cache=&nsPageCache{limit:int64((1<<20)/count)}
                    // Warm the requests once; record actual misses during the next round.
                    for _,req:=range reqs {
                       h,e:=fetch(req);if e!=nil||h!=expected[req]{t.Fatal("warm shape changed",e)}
                    }
                    beforeReads:=g.reads.Load()
                    gate:=make(chan struct{})
                    var wg sync.WaitGroup
                    per:=make([][]int64,clients)
                    for j:=range clients {
                        wg.Go(func(){
                           <-gate
                           for i:=0;i<60;i++{
                              req:=reqs[(i*9+j)%len(reqs)]
                              begin:=time.Now();h,e:=fetch(req);dt:=time.Since(begin).Nanoseconds()
                              if e!=nil||h!=expected[req]{t.Error("timed shape changed",e)}
                              per[j]=append(per[j],dt)
                           }
                        })
                    }
                    before:=time.Now();close(gate);wg.Wait();wall:=time.Since(before)
                    var all []int64
                    for _,v:=range per{all=append(all,v...)}
                    sort.Slice(all,func(i,j int)bool{return all[i]<all[j]})
                    exact+=len(all)
                    t.Logf("MA3082_PAIR shape=%s clients=%d rep=%d arm=%d misses=%d p50=%d p95=%d burst=%d",
                        shape,clients,rep,arm,g.reads.Load()-beforeReads,all[(len(all)-1)/2],all[(len(all)-1)*95/100],wall.Nanoseconds())
                }
            }
        }
    }
    t.Logf("MA3082 exact signed span reads=%d pages=%d",exact,s.ns.obj.pages())
}
