from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4218","MA4224")
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('[]float64{0, 10, 20, 40, 80, 160, 320, 640, 1280, 2560, 5120}',
    '[]float64{0,10,20,40,80,160,240,280,320,360,400,440,480,520,560,600,640,1280,2560,5120}')
one('[]string{"stock", "pieces", "layout"}','[]string{"stock","layout","base-layout"}')
one('ma4208Offers.Store(0)','''if mode=="base-layout"{ma4208Mode.Store(3)}
    ma4224BaseOffers.Store(0)
    ma4224BaseIntervals.Store(0)
    ma4208Offers.Store(0)''')
one('ma4218Report(t, frontier.rows, p, family, mode)','''ma4218Report(t,frontier.rows,p,family,mode)
    if mode=="base-layout" && ma4224BaseOffers.Load()==0 {t.Fatal("the actual checkpoint emitted no directly supported dependencies")}
    t.Logf("MA4224 base-quotes family=%s mode=%s offers=%d intervals=%d",family,mode,ma4224BaseOffers.Load(),ma4224BaseIntervals.Load())''')
one('const key = "evidence/trajectory.safetensors"', """order:=map[[32]byte]int{}
    for i,v:=range versions {order[sha256.Sum256(v)]=steps[i]}
    if len(order)!=len(steps){t.Fatal("fixture checkpoints share content identity")}
    ma4224Epochs.Store(&order)
    defer ma4224Epochs.Store(nil)
    const key = "evidence/trajectory.safetensors" """)
b.write_text(s+'\nvar ma4224BaseOffers,ma4224BaseIntervals atomic.Int32\nvar ma4224Epochs atomic.Pointer[map[[32]byte]int]\n')
