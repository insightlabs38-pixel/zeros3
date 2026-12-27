package main
import(
 "bytes"
 "crypto/sha256"
 "crypto/tls"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "net/http/httptrace"
 "os"
 "runtime"
 "sync"
 "sync/atomic"
 "time"
)
func peak(a *atomic.Int64,v int64){for old:=a.Load();v>old;old=a.Load(){if a.CompareAndSwap(old,v){return}}}
func main(){
 if len(os.Args)!=2{panic("owner source")}
 p,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};if fmt.Sprintf("%x",sha256.Sum256(p))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{panic("source identity")}
 fmt.Println("version",runtime.Version())
 for rep:=0;rep<3;rep++{for lane:=0;lane<6;lane++{
  arm:=(rep+lane)%6;h2:=arm>=3;limit:=[]int{1,4,0}[arm%3];var conns,activeConn,peakConn,activeReq,peakReq atomic.Int64
  var states sync.Map
  srv:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   n:=activeReq.Add(1);peak(&peakReq,n);defer activeReq.Add(-1);time.Sleep(3*time.Millisecond)
   http.ServeContent(w,r,"source.go",time.Time{},bytes.NewReader(p))
  }))
  srv.EnableHTTP2=h2;srv.Config.ConnState=func(c net.Conn,s http.ConnState){
   switch s{case http.StateNew:conns.Add(1);states.Store(c,true);peak(&peakConn,activeConn.Add(1));case http.StateClosed,http.StateHijacked:if _,ok:=states.LoadAndDelete(c);ok{activeConn.Add(-1)}}
  }
  srv.StartTLS()
  tr:=srv.Client().Transport.(*http.Transport).Clone();tr.MaxConnsPerHost=limit;tr.MaxIdleConnsPerHost=16;tr.MaxIdleConns=32;tr.ForceAttemptHTTP2=h2
  if !h2{tr.TLSNextProto=map[string]func(string,*tls.Conn)http.RoundTripper{}}
  cli:=&http.Client{Transport:tr,Timeout:10*time.Second}
  var got,reuse atomic.Int64;seen:=map[net.Conn]bool{};var mu sync.Mutex
  start:=time.Now();var firstErr atomic.Pointer[error]
  for wave:=0;wave<3;wave++{
   var wg sync.WaitGroup;begin:=make(chan struct{})
   for worker:=0;worker<32;worker++{wg.Add(1);go func(i int){defer wg.Done();<-begin
    for j:=0;j<2;j++{n:=4096;if j==1{n=16384};at:=(wave*300001+i*9719+j*117)%(len(p)-n)
     req,e:=http.NewRequest(http.MethodGet,srv.URL,nil);if e!=nil{firstErr.CompareAndSwap(nil,&e);return};req.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",at,at+n-1))
     req=req.WithContext(httptrace.WithClientTrace(req.Context(),&httptrace.ClientTrace{GotConn:func(x httptrace.GotConnInfo){got.Add(1);if x.Reused{reuse.Add(1)};mu.Lock();seen[x.Conn]=true;mu.Unlock()}}))
     resp,e:=cli.Do(req);if e!=nil{firstErr.CompareAndSwap(nil,&e);return};b,e:=io.ReadAll(resp.Body);resp.Body.Close()
     if e!=nil||resp.StatusCode!=206||!bytes.Equal(b,p[at:at+n])||h2!=(resp.ProtoMajor==2){e=fmt.Errorf("exact local response %v %d %s",e,resp.StatusCode,resp.Proto);firstErr.CompareAndSwap(nil,&e);return}
    }
   }(worker)}
   close(begin);wg.Wait();if e:=firstErr.Load();e!=nil{panic(*e)};time.Sleep(5*time.Millisecond)
  }
  elapsed:=time.Since(start);tr.CloseIdleConnections();srv.Close();if got.Load()!=192{panic("actual request count")}
  fmt.Printf("rep=%d h2=%v max_conns=%d requests=%d exact_bytes=%d client_distinct=%d reused=%d server_new=%d server_peak=%d handlers_peak=%d wall=%s\n",rep,h2,limit,got.Load(),32*3*(4096+16384),len(seen),reuse.Load(),conns.Load(),peakConn.Load(),peakReq.Load(),elapsed)
 }}
}
