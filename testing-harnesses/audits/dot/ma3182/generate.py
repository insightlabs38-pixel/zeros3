from pathlib import Path
import sys,subprocess
owner,profile,out=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3180/generate.py'),str(owner),str(profile),str(out)],check=True)
e=out/'zeros3.go'
s=e.read_text()
def replace(x,a,b):
    if x.count(a)!=1:raise SystemExit("pinned marker changed: "+a[:65])
    return x.replace(a,b)
s=replace(s,'var ma3180High atomic.Int64','''var ma3180High atomic.Int64
var ma3182Peak atomic.Int64
var ma3182Mu sync.Mutex
var ma3182Held = map[*authCtx]int64{}
var ma3182Total int64

func ma3182Update(c *authCtx, done bool){
    ma3182Mu.Lock()
    old,registered:=ma3182Held[c]
    if done{
        if registered{delete(ma3182Held,c);ma3182Total-=old}
    }else if registered {
        ma3182Held[c]=c.pieceBytes
        ma3182Total+=c.pieceBytes-old
        if ma3182Total>ma3182Peak.Load(){ma3182Peak.Store(ma3182Total)}
    }
    ma3182Mu.Unlock()
}
''')
s=replace(s,'if bg&&whole&&ma3180Budget.Load()>0{ctx.pieceCap=ma3180Budget.Load()}','''if bg&&whole&&ma3180Budget.Load()>0{
    ctx.pieceCap=ma3180Budget.Load()
    ma3182Mu.Lock()
    ma3182Held[ctx]=0
    ma3182Mu.Unlock()
}''')
s=replace(s,'if c.probeOnly&&ma3180Budget.Load()>0{','if c.probeOnly&&ma3180Budget.Load()>0{\n ma3182Update(c,false)')
s=replace(s,'func (c *authCtx) close() {\n\tc.pfwg.Wait()','func (c *authCtx) close() {\n\tc.pfwg.Wait()\n ma3182Update(c,true)')
e.write_text(s)
f=out/'audit_cap_replay_test.go';t=f.read_text()
t=t.replace('"sync/atomic";','"sync";"sync/atomic";').replace('TestMA3180PieceCapReplay','TestMA3182LibarchiveCaps')
t=t.replace('keys := []string{"curl-8.23.0.tar.gz", "curl-8.24.0.tar.gz"}','keys := []string{"libarchive-3.8.7.tar.gz", "libarchive-3.8.8.tar.gz", "libarchive-3.8.9.tar.gz"}')
t=t.replace('"lr735", "fixture"','"lr803", "fixture"')
a=t.index('    defer ma3180Budget.Store(0)')
t=t[:a]+'''    defer ma3180Budget.Store(0)
    orders:=[3][4]int{{0,1,2,3},{1,3,0,2},{2,0,3,1}}
    caps:=[4]int64{8<<20,12<<20,16<<20,8<<20}
    exact:=0
    for readers:=1;readers<=2;readers++{
        for round,order:=range orders{
            for _,arm:=range order{
                cap:=caps[arm]
                ma3180Budget.Store(cap);ma3180High.Store(0);ma3182Peak.Store(0)
                var count,stored atomic.Int64
                l.s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,_ int32,_ int64,n,_ uint32,_ byte,_,_ int64){
                    count.Add(1);stored.Add(int64(n))
                }}
                var mem0,mem1 runtime.MemStats
                runtime.ReadMemStats(&mem0)
                ts,tc:=time.Now(),fb13CPU()
                var bodies [2][]byte
                var errs [2]error
                var group sync.WaitGroup
                start:=make(chan struct{})
                for i:=0;i<readers;i++{
                    group.Add(1)
                    go func(i int){defer group.Done();<-start;bodies[i],errs[i]=l.s.manifestBytes(man)}(i)
                }
                close(start)
                group.Wait()
                cpu,wall:=fb13CPU()-tc,time.Since(ts)
                runtime.ReadMemStats(&mem1)
                l.s.packTrace=nil
                for i:=0;i<readers;i++{mustOK(t,errs[i]);if !bytes.Equal(bodies[i],want){t.Fatal("wrong source bytes")};exact++}
                ma3182Mu.Lock();leaked:=ma3182Total!=0||len(ma3182Held)!=0;ma3182Mu.Unlock()
                if leaked||count.Load()==0||ma3180High.Load()==0||ma3182Peak.Load()>int64(readers)*cap{t.Fatal("invalid retained footprint",ma3180High.Load(),ma3182Peak.Load(),cap,count.Load())}
                t.Logf("MA3182_LANE readers=%d round=%d arm=%d cap=%d high=%d overlap=%d reads=%d stored=%d allocated=%d cpu=%d ns=%d",readers,round,arm,cap,ma3180High.Load(),ma3182Peak.Load(),count.Load(),stored.Load(),mem1.TotalAlloc-mem0.TotalAlloc,cpu.Nanoseconds(),wall.Nanoseconds())
            }
        }
    }
    t.Logf("MA3182 exact materializations=%d source_bytes=%d",exact,len(want))
}
'''
f.write_text(t)
