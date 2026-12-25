"""Lab-only matched-eligibility comparison on AP. Reuse the verified
AU and BA implementations. Never use dictionary or reference codecs.
One image for baseline, in-flight, completed-window, and combined arms."""
from pathlib import Path
import sys
fan,live,packed,out=map(Path,sys.argv[1:])
s=(live/'zeros3.go').read_text()
au=(fan/'zeros3.go').read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
a=au.index('type packDecodeFlight struct')
b=au.index('// Each reader has the same snapshot',a)
block=au[a:b].replace('r.trace.DecodeCopies.Add(1)','r.trace.JoinCopies.Add(1);r.trace.DecodeCopies.Add(1)')
edit('// packLiveDecode borrows',block+'''
var joinArm=os.Getenv("JOIN")
var joinFlight=joinArm=="flight"||joinArm=="both"
var joinWindow=joinArm=="live"||joinArm=="both"
func (r *packRunReader) joinRecord(w *packRunWindow,sum [32]byte,l packLoc,dst []byte)([]byte,error){
 if joinFlight {return r.decodeTogether(w,sum,l,dst)}
 return r.record(w,sum,l,dst)
}
// packLiveDecode borrows''')
edit('type packTrace struct {','type packTrace struct {\n JoinCopies, Eligible atomic.Int64')
edit('liveDecodes [64]packLiveDecode','decodeFlights [16]packDecodeFlight\n liveDecodes [64]packLiveDecode')
edit('b, err := r.record(w, sum, l, dst)\n\tif err == nil && len(b)', 'b,err:=r.joinRecord(w,sum,l,dst)\n if err==nil && len(b)')
edit('if r.stream == nil {\n\t\treturn r.scratch(n)', 'if r.stream==nil || !joinWindow {\n return r.scratch(n)')
edit('return r.liveRecord(w, sum, l, dst)', '''if r.trace!=nil{r.trace.Eligible.Add(1)}
 if joinWindow {return r.liveRecord(w,sum,l,dst)}
 return r.joinRecord(w,sum,l,dst)''')
(out/'zeros3.go').write_text(s)
s=packed.read_text()
edit('before := current()', '''joined,eligible:=tr.JoinCopies.Load(),tr.Eligible.Load()
 before:=current()''')
edit('after := current()', '''after:=current()
 fmt.Printf("join=%s arm=%s eligible=%d joined=%d active=%d\\n",spec,joinArm,tr.Eligible.Load()-eligible,tr.JoinCopies.Load()-joined,tr.DecodeCopies.Load()-copies0-(tr.JoinCopies.Load()-joined))''')
(out/'lab.go').write_text(s)
# The standalone flight fixture hands in a rotating destination directly.
# Honor the second mechanism's loan before reusing that destination.
s=(fan/'zeros3_astra_fan_test.go').read_text()
edit('clear(dst)', 'pr.releaseRun(); clear(dst)')
(out/'fan_test.go').write_text(s)
# Observe quiescent ownership only after all request handlers exit.
# Normal samples still include the last HTTP handler where applicable.
s=(out/'lab.go').read_text()
s=s.rstrip()
assert s.endswith('}')
s=s[:-1]+'''
 ts.Close()
 var live,pending int
 for i:=range l.s.liveDecodes {
  slot:=&l.s.liveDecodes[i];slot.mu.Lock()
  if slot.owner!=nil||slot.wire!=nil||slot.data!=nil {live++}
  slot.mu.Unlock()
 }
 for i:=range l.s.decodeFlights {
  f:=&l.s.decodeFlights[i];f.mu.Lock()
  if f.st!=nil||f.wire!=nil||f.waiters!=nil||f.n!=0 {pending++}
  f.mu.Unlock()
 }
 fmt.Printf("drained=%s active=%d pending=%d streams=%d\\n",joinArm,live,pending,l.s.pipeStreams.Load())
 if live+pending!=0 || l.s.pipeStreams.Load()!=0 {t.Fatal("retained decoder")}
 report("drained")
}
'''
(out/'lab.go').write_text(s)
