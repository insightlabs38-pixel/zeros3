"""Three dispatch policies, same executable with all CF checks. Only the
lab may switch policy, between fully drained cells. No counter for raw
blocks in expanded. Count all codec attempts including abandoned reads."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('type serialSlot struct {','''var labPolicy atomic.Int32
var labRecords, labExpansion, labTaken, labWaves atomic.Int64
type serialSlot struct {''')
sub('if !wave && !prefix && packed','if labPolicy.Load()!=0 && !wave && !prefix && packed')
sub('p.retry = true','p.retry = labPolicy.Load()==2')
sub('wave := p.retry','wave := p.retry\n if wave {labWaves.Add(1)}')
sub("g.delivered.Store(true)", "if g.delivered.CompareAndSwap(false,true){labTaken.Add(1)}")
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'''
    if l.codec!=packCodecRaw {
        labRecords.Add(1)
        labExpansion.Add(int64(l.logical))
    }''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021" {
        labPolicy.Store(int32(mode-'0'))
        for _,c:=range []*atomic.Int64{&labRecords,&labExpansion,&labTaken,&labWaves}{c.Store(0)}
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.pipeInterest {
        if l.s.pipeInterest[i].Load()!=0 || l.s.runInterest[i].Load()!=0 {t.Fatal("stranded interest")}
    }
    fmt.Printf("work expanded=%d records=%d deliveries=%d retries=%d\\n",labExpansion.Load(),labRecords.Load(),labTaken.Load(),labWaves.Load())''')
assert s.rstrip().endswith('}')
(d/'lab.go').write_text(s.rstrip()+'\n}\n')
