from pathlib import Path
import hashlib
import sys
src,dst=map(Path,sys.argv[1:])
raw=src.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="93b6667f8a329e47b1c67633d86f2f1fd1ebf6ee"
s=raw.decode().replace("LR1194","LR1196").replace("lr1194","lr1196").replace("PacedPeerTransport","SharedPacedPeers")
s=s.replace('"strconv"','"strconv"\n "fmt"')
s=s.replace('995384 + 97103*i','1395389 + 67121*i').replace('64 << 20','32 << 20')
s=s.replace('var locked sync.Mutex\n\theld := &gzOut{}\n\theld.w, _ = gzip.NewWriterLevel(&held.b, gzip.BestSpeed)', '''var writerCreates atomic.Int64
    var active,peak atomic.Int64
    variableWriters := sync.Pool{New:func() any {
        writerCreates.Add(1)
        w,_:=gzip.NewWriterLevel(io.Discard,gzip.BestSpeed)
        return w
    }}
    var pace sync.Mutex
    var next time.Time''')
s=s.replace('''				var x *gzOut
''','''                var x *gzOut
''')
a=s.index('                var x *gzOut');b=s.index('\n\t\t\t\tout.Header().Set("Content-Encoding"',a)
s=s[:a]+'''                var buffer *bytes.Buffer
                var writer *gzip.Writer
                if arm==2 {
                    x:=pool.Get().(*gzOut)
                    defer pool.Put(x)
                    buffer,writer=&x.b,x.w
                }else{
                    buffer,writer=&bytes.Buffer{},variableWriters.Get().(*gzip.Writer)
                }
                buffer.Reset()
                writer.Reset(buffer)
                _,writeErr:=writer.Write(payload)
                closeErr:=writer.Close()
                if arm==3{
                    writer.Reset(io.Discard)
                    variableWriters.Put(writer)
                }
                if writeErr!=nil||closeErr!=nil{
                    out.WriteHeader(500)
                    return
                }
                payload=buffer.Bytes()'''+s[b:]
s=s.replace('start := time.Now()\n\t\tfor sent', '''depth:=active.Add(1)
        defer active.Add(-1)
        for hi:=peak.Load();depth>hi&&!peak.CompareAndSwap(hi,depth);hi=peak.Load(){}
        for sent''')
s=s.replace('limit := start.Add(time.Duration(int64(after) * 8000 / max(rate, 1)))', '''pace.Lock()
            next=maxTimeLR1196(time.Now(),next).Add(time.Duration(int64(after-sent)*8000/max(rate,1)))
            limit:=next
            pace.Unlock()''')
s=s.replace('len(stock) < 200<<10','len(stock) < 100<<10')
a=s.index('\tfor _, rate := range');b=s.index('\n\tfor arm := range 4',a)
s=s[:a]+'''    for _, rate := range []int64{100,400,1000} {
        mbps.Store(rate)
        for _,clients:=range []int{1,4}{
            for round:=-2;round<6;round++{
                for k:=range 4{
                    arm:=(round+k+4)%4
                    m:=int64(arm+1)
                    if arm==0||arm==3{m=0}
                    // Keep a naturally warm pool: no forced GC during
                    // each request or each burst. Counters observe reality.
                    if arm==1{m=2};if arm==2{m=3}
                    mode.Store(m)
                    written.Store(0);peak.Store(0)
                    pace.Lock();next=time.Time{};pace.Unlock()
                    startNew:=poolCreates.Load()+writerCreates.Load()
                    var before,after runtime.MemStats
                    runtime.ReadMemStats(&before)
                    cpu,start:=lr1196CPU(t),time.Now()
                    errorsSeen:=make(chan error,clients)
                    goAt:=make(chan struct{})
                    for range clients{
                        go func(){
                            <-goAt
                            res,raw,e:=paced.signAndDo(ctx,http.MethodPost,nativeBatchDescribe,req,nil)
                            if e==nil&&(res.StatusCode!=200||res.ProtoMajor!=2||sha256.Sum256(raw)!=want||res.Uncompressed!=(m!=0)){
                                e=fmt.Errorf("signed response differs arm=%d",arm)
                            }
                            errorsSeen<-e
                        }()
                    }
                    close(goAt)
                    for range clients{mustOK(t,<-errorsSeen)}
                    ns:=time.Since(start).Nanoseconds()
                    cpu=lr1196CPU(t)-cpu
                    runtime.ReadMemStats(&after)
                    if round>=0{
                        t.Logf("LR1196 rate=%d clients=%d r=%d arm=%d bytes=%d alloc=%d cpu_ns=%d ns=%d writer_new=%d peak=%d",rate,clients,round,arm,written.Load(),after.TotalAlloc-before.TotalAlloc,cpu,ns,poolCreates.Load()+writerCreates.Load()-startNew,peak.Load())
                    }
                }
            }
        }
    }
'''+s[b:]
s+='\nfunc maxTimeLR1196(a,b time.Time)time.Time {if a.After(b){return a};return b}\n'
dst.write_text(s)
