"""Use the real CF allocator, its two sync.Pools with compact sizing,
then DK. Account charged capacity separately from Go allocation counters.
Each sequence begins after two GCs. Never force collection within a turn."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
cf=Path('zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
a='func getRunBuf(n int) []byte'
i=s.index(a)
j=s.index('// ---- the pack descriptor cache',i)
legacy=cf[cf.index('var packRunBufs, packRunArenas'):cf.index('func getRunBuf(')]
sub(s[i:j],legacy+'''
var bankMode atomic.Int32
var bankCost struct{
    requests, input, arena, small, freshInput, freshArena, needFresh, totalCap atomic.Int64
}

func getRunBuf(n int, output bool) []byte {
    bankCost.requests.Add(1)
    var v []byte
    fresh:=false
    if bankMode.Load()==2{
        v,fresh=runBuffers.inventory().takeMeasured(n)
    }else{
        pool,limit:=&packRunBufs,packRunMaxStored
        if output{pool,limit=&packRunArenas,packRunMaxLogical}
        if bp,_:=pool.Get().(*[]byte);bp!=nil{
            if cap(*bp)>=n {v=(*bp)[:n]} else {bankCost.small.Add(1)}
        }
        if v==nil{
            fresh=true
            size:=runBufClass(n,limit)
            if bankMode.Load()==1 {_,size=runBinOf(n)}
            v=make([]byte,n,size)
        }
    }
    if output{bankCost.arena.Add(int64(n))}else{bankCost.input.Add(int64(n))}
    bankCost.totalCap.Add(int64(cap(v)))
    if fresh{
        bankCost.needFresh.Add(int64(n))
        if output{bankCost.freshArena.Add(int64(cap(v)))}else{bankCost.freshInput.Add(int64(cap(v)))}
    }
    return v
}
func putRunBuf(v []byte, output bool){
    if cap(v)==0{return}
    if bankMode.Load()==2{runBuffers.inventory().give(v);return}
    pool:=&packRunBufs
    if output{pool=&packRunArenas}
    pool.Put(&v)
}

''')
i=s.index('func (p *runInventory) take(')
j=s.index('\n}',i)
block=s[i:j]
sub(block,block.replace('take(n int) []byte','takeMeasured(n int) ([]byte,bool)').replace('return v[:n]','return v[:n],false').replace('return make([]byte, n, size)','return make([]byte,n,size),true'))
for arg in ['r.buf','r.arena','a.allocation']:
    s=s.replace('putRunBuf('+arg+')','putRunBuf('+arg+','+str(arg=='r.arena').lower()+')')
sub('getRunBuf(int(size))','getRunBuf(int(size),false)')
sub('getRunBuf(n)','getRunBuf(n,true)')
(d/'zeros3.go').write_text(s)
lab=d/'lab.go'
s=lab.read_text()
keys='requests input arena small freshInput freshArena needFresh totalCap'.split()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for turn,mode:=range "012012120201210102021"{
    bankMode.Store(int32(mode-'0'))
    runtime.GC()
    runtime.GC()
    for step,spec:=range strings.Fields(os.Getenv("CASES")){
        fmt.Printf("turn=%d mode=%c step=%d spec=%s\\n",turn,mode,step,spec)
        '''+';'.join('bankCost.'+k+'.Store(0)' for k in keys))
sub('active.Wait()', 'active.Wait()\nfmt.Printf("bank '+' '.join(k+'=%d' for k in keys)+'\\n",'+','.join('bankCost.'+k+'.Load()' for k in keys)+')')
lab.write_text(s.rstrip()+'\n}\n')
