"""Build a separate experiment for stage occupancy. Compare the original
static assignment with dynamic handoff. Durations include descheduling and
overlap. Successful publication and reopen still use the upload oracle."""
from pathlib import Path
import sys
src,out,lab=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
keys='pipes batches inputB streamNS sumNS writerWaitNS writerNS streamWaitNS stolenB claims joinNS streamBacklog'.split()
sub('type ingestPipe struct {','var hand struct{'+','.join(keys)+' atomic.Int64}\ntype ingestPipe struct {')
sub('p.share = objSum != nil','p.share = objSum != nil && os.Getenv("DUPLEX")=="on"')
sub('p.streamWG.Add(1)','p.streamWG.Add(1);hand.pipes.Add(1)')
sub('for b := range p.streamCh {','for b:=range p.streamCh{before:=time.Now()')
sub('h.Write(b.buf[:b.end])','h.Write(b.buf[:b.end]);if len(p.streamCh)>0{hand.streamBacklog.Add(1)}')
sub('b.sums[i] = sha256.Sum256(b.buf[b.cuts[i-1]:b.cuts[i]])','hand.stolenB.Add(int64(b.cuts[i]-b.cuts[i-1]));b.sums[i]=sha256.Sum256(b.buf[b.cuts[i-1]:b.cuts[i]])')
sub('b.joined <- struct{}{}','hand.claims.Add(1);b.joined<-struct{}{}')
sub('p.release(b)\n\t}\n}', 'hand.streamNS.Add(time.Since(before).Nanoseconds());p.release(b)\n}\n}')
sub('for b := range p.sumCh {','for b:=range p.sumCh{before:=time.Now()')
sub('<-b.joined','wait:=time.Now();<-b.joined;hand.joinNS.Add(time.Since(wait).Nanoseconds())')
sub('b.ready <- struct{}{}','hand.sumNS.Add(time.Since(before).Nanoseconds());b.ready<-struct{}{}')
sub('p.streamWG.Wait()','at:=time.Now();p.streamWG.Wait();hand.streamWaitNS.Add(time.Since(at).Nanoseconds())')
sub('queue = queue[1:]\n\t\t<-b.ready','''queue=queue[1:]
    wait:=time.Now();<-b.ready
    hand.writerWaitNS.Add(time.Since(wait).Nanoseconds())
    write:=time.Now();defer func(){hand.writerNS.Add(time.Since(write).Nanoseconds())}()''')
sub('b.refs.Store(2)\n\t\tp.streamCh <- b','hand.inputB.Add(int64(b.end));hand.batches.Add(1);b.refs.Store(2);p.streamCh<-b')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('runtime.ReadMemStats(&a)', ';'.join('hand.'+k+'.Store(0)' for k in keys)+';runtime.ReadMemStats(&a)')
sub('ts.Close()','''fmt.Printf("handoff '''+' '.join(k+'=%d' for k in keys)+'\\n",'+','.join('hand.'+k+'.Load()' for k in keys)+''')
    if hand.stolenB.Load()>hand.inputB.Load()||hand.inputB.Load()>int64(count*size)||hand.claims.Load()>hand.batches.Load(){t.Fatal("impossible lane work")}
    if os.Getenv("DUPLEX")!="on"&&hand.claims.Load()!=0{t.Fatal("disabled")}
    ts.Close()''')
(out/'lab.go').write_text(s)
