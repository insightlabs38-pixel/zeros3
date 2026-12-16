from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4442TraceGeometryNative','TestMA4448RateLimitedRangeReplay').replace('MA4442 round', 'MA4448 round')
s=s.replace('"bytes"', '"bytes"\n"context"\n"sync"\n"time"')
i=s.index('func TestMA4448RateLimitedRangeReplay(')
s=s[:i]+'''type link4448 struct {
    mu sync.Mutex
    delay time.Duration
    bytesPerSec int64
    next time.Time
}
func (l *link4448) configure(delay time.Duration, rate int64) {
    l.mu.Lock()
    l.delay,l.bytesPerSec,l.next=delay,rate,time.Time{}
    l.mu.Unlock()
}
func wait4448(ctx context.Context,d time.Duration)error{
    if d<=0{return nil}
    timer:=time.NewTimer(d);defer timer.Stop()
    select{case <-ctx.Done():return ctx.Err();case <-timer.C:return nil}
}
func (l *link4448) serve(h http.Handler,w http.ResponseWriter,r *http.Request){
    l.mu.Lock();d,b:=l.delay,l.bytesPerSec;l.mu.Unlock()
    if r.Method!=http.MethodGet || b<=0 {h.ServeHTTP(w,r);return}
    if wait4448(r.Context(),d)!=nil{return}
    h.ServeHTTP(&writer4448{ResponseWriter:w, link:l,ctx:r.Context(),rate:b},r)
}
type writer4448 struct{
    http.ResponseWriter
    link *link4448
    ctx context.Context
    rate int64
}
func(w *writer4448) Unwrap()http.ResponseWriter{return w.ResponseWriter}
func(w *writer4448) Write(b []byte)(int,error){
    n:=0
    for len(b)>0{
        take:=min(len(b),64<<10)
        w.link.mu.Lock()
        start:=time.Now()
        if w.link.next.After(start){start=w.link.next}
        end:=start.Add(time.Duration(int64(time.Second)*int64(take)/w.rate))
        w.link.next=end
        w.link.mu.Unlock()
        if e:=wait4448(w.ctx,time.Until(end));e!=nil{return n,e}
        done,e:=w.ResponseWriter.Write(b[:take]);n+=done
        if e!=nil{return n,e};if done!=take{return n,fmt.Errorf("short link write")}
        b=b[take:]
    }
    return n,nil
}

'''+s[i:]
a='remote := httptest.NewServer(NewServer(dst, creds, "us-east-1"))'
assert s.count(a)==1
s=s.replace(a,'''link:=&link4448{}
	remoteHandler:=NewServer(dst,creds,"us-east-1")
	remote:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){link.serve(remoteHandler,w,r)}))''')
a='for round := range 2 {'
assert s.count(a)==1
s=s.replace(a,'''for _, shape:=range []struct{label string;delay time.Duration;rate int64}{
        {"low-rtt",4*time.Millisecond,128<<20},
        {"higher-rtt",25*time.Millisecond,64<<20},
    } {
    for round := range 2 {''')
s=s.replace('remoteCacheBytes = 16 << 20','link.configure(shape.delay,shape.rate)\n remoteCacheBytes = 16<<20')
s=s.replace('var logical int64','var logical int64\n start:=time.Now()')
a='''			finish()
			x := cl.snapshot()'''
assert s.count(a)==1
s=s.replace(a,'''            elapsed:=time.Since(start).Nanoseconds()
			finish()
			x := cl.snapshot()''')
s=s.replace('MA4448 round=%d arm=%d logical=%d remote_bytes=%d gets=%d pref_pages=%d hits=%d", round, arm, logical, x.GetBytes, x.Gets, x.PrefetchPages, x.PageHits','MA4448 link=%s round=%d arm=%d logical=%d remote_bytes=%d gets=%d pref_pages=%d hits=%d wall_ns=%d",shape.label,round,arm,logical,x.GetBytes,x.Gets,x.PrefetchPages,x.PageHits,elapsed')
at=s.rfind('\n}')
s=s[:at]+'\n  }'+s[at:]
p.write_text(s)
