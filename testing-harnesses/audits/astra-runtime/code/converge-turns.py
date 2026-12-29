"""0 CF, 1 mixed pipeline + serial, 2 all foreground serial.
Count actual transferred record bytes in both directions. No decoded
byte is counted on an attempted or refused loan. A new pipeline may
consume an earlier pipeline's page while a serial owner is still live."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
sub('type serialSlot struct {','''var labPolicy atomic.Int32
var expandedLab,fromSerial,toSerial,pipelinePair atomic.Int64
type serialSlot struct {''')
sub('if !prefix && packed && count > 1','if labPolicy.Load()==1 && !prefix && packed && count>1')
sub('if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 {','if rng.end-rng.start+1 < pipeMinRange || pipeWorkers<2 || !bg && labPolicy.Load()==2 {')
sub('type serialRecord struct {','type serialRecord struct {\n pipeSource bool')
sub('type manifestReader struct {','type manifestReader struct {\n pipeConsumer bool')
sub('v, err := p.plan.next()','p.plan.pipeConsumer=true;v,err:=p.plan.next();p.plan.pipeConsumer=false')
sub('r.data = dst\n','r.pipeSource=m.pipeConsumer;r.data=dst\n')
sub('tr.SerialShared.Add(int64(len(r.data)))','''tr.SerialShared.Add(int64(len(r.data)))
                    size:=int64(len(r.data))
                    switch {
                    case m.pipeConsumer && r.pipeSource:pipelinePair.Add(size)
                    case m.pipeConsumer:fromSerial.Add(size)
                    case r.pipeSource:toSerial.Add(size)
                    }''')
a='func (r *packRunReader) record(w *packRunWindow, sum [32]byte, l packLoc, dst []byte) ([]byte, error) {'
sub(a,a+'\n if l.codec!=packCodecRaw {expandedLab.Add(int64(l.logical))}')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021" {
        labPolicy.Store(int32(mode-'0'))
        for _,c:=range []*atomic.Int64{&expandedLab,&fromSerial,&toSerial,&pipelinePair}{c.Store(0)}
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)''')
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.runInterest{if l.s.runInterest[i].Load()!=0{t.Fatal("lost interest")}}
    for i:=range l.s.serialRuns{if l.s.serialRuns[i].current!=nil{t.Fatal("retained owner")}}
    fmt.Printf("work expanded=%d toPipe=%d toSerial=%d between=%d\\n",expandedLab.Load(),fromSerial.Load(),toSerial.Load(),pipelinePair.Load())''')
assert s.rstrip().endswith('}')
(d/'lab.go').write_text(s.rstrip()+'\n}\n')
