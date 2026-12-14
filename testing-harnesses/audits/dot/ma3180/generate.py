from pathlib import Path
import subprocess,sys
owner,prof,out=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3176/generate.py'),str(prof),str(out/'audit_cap_replay_test.go')],check=True)
s=owner.read_text()
def insert(src,a,x):
    if src.count(a)!=1: raise SystemExit("pinned marker changed")
    return src.replace(a,x)
s=insert(s,"func (s *Store) newAuthCtx()",'''var ma3180Budget atomic.Int64
var ma3180High atomic.Int64

func (s *Store) newAuthCtx()''')
s=insert(s,'''	ctx.probeOnly = bg
	ctx.structuredRange = structuredRange
	ctx.prefetch =''','''    ctx.probeOnly = bg
    if bg&&whole&&ma3180Budget.Load()>0{ctx.pieceCap=ma3180Budget.Load()}
    ctx.structuredRange = structuredRange
    ctx.prefetch =''')
s=insert(s,'''	c.pieceBytes += p.Len
	return data''','''    c.pieceBytes += p.Len
    if c.probeOnly&&ma3180Budget.Load()>0{
        for old:=ma3180High.Load();old<c.pieceBytes;old=ma3180High.Load(){
            if ma3180High.CompareAndSwap(old,c.pieceBytes){break}
        }
    }
    return data''')
(out/'zeros3.go').write_text(s)
f=out/'audit_cap_replay_test.go';t=f.read_text()
t=t.replace('"maps";','').replace('"slices";','"runtime";"sync/atomic";"time";')
t=t.replace('TestMA3176PackReadAttribution','TestMA3180PieceCapReplay')
a=t.index('    type tap struct')
t=t[:a]+'''    defer ma3180Budget.Store(0)
    orders:=[5][4]int{{0,1,2,3},{1,3,0,2},{2,0,3,1},{3,2,1,0},{0,3,1,2}}
    caps:=[4]int64{8<<20,12<<20,16<<20,8<<20}
    for round,order:=range orders{
        for _,arm:=range order{
            cap:=caps[arm]
            ma3180Budget.Store(cap);ma3180High.Store(0)
            var count,stored atomic.Int64
            l.s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,_ int32,_ int64,n,_ uint32,codec byte,_,_ int64){
                if codec!=packCodecRaw{panic("packed raw source control changed")}
                count.Add(1);stored.Add(int64(n))
            }}
            var mem0,mem1 runtime.MemStats
            runtime.ReadMemStats(&mem0)
            ts,tc:=time.Now(),fb13CPU()
            b,e:=l.s.manifestBytes(man)
            cpu,wall:=fb13CPU()-tc,time.Since(ts)
            runtime.ReadMemStats(&mem1)
            l.s.packTrace=nil
            mustOK(t,e)
            if !bytes.Equal(b,want)||count.Load()<200||ma3180High.Load()>cap||ma3180High.Load()==0{t.Fatal("wrong proof or unexercised requested bound",ma3180High.Load(),cap,count.Load())}
            t.Logf("MA3180_LANE round=%d arm=%d cap=%d high=%d reads=%d stored=%d allocated=%d cpu=%d ns=%d",round,arm,cap,ma3180High.Load(),count.Load(),stored.Load(),mem1.TotalAlloc-mem0.TotalAlloc,cpu.Nanoseconds(),wall.Nanoseconds())
        }
    }
    t.Log("MA3180 exact materializations=20")
}
'''
t=t.replace('"sync";','')
f.write_text(t)
