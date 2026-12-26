"""Same binary. Separate serial decoding and handing off ready data.
Counters count extra bytes per response write, not physical I/O."""
from pathlib import Path
import sys
out,trial,lab=map(Path,sys.argv[1:])
s=(trial/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('func allowPackedWrites(rd objectReader) {','''var packedPolicy=os.Getenv("PACKED_WRITES")
var serialExtra,pipeExtra,serialJoined,pipeJoined atomic.Int64
func allowPackedWrites(rd objectReader) {''')
sub('r.packedWrites = !r.admit','r.packedWrites = !r.admit && (packedPolicy=="both"||packedPolicy=="serial")')
sub('r.packedWrites = true','r.packedWrites = packedPolicy=="both"||packedPolicy=="ready"')
sub('return buf[off : off+n : off+n]', '''if n>len(data){pipeExtra.Add(int64(n-len(data)));pipeJoined.Add(1)}
 return buf[off:off+n:off+n]''')
sub('return buf[:n:n]\n}\n\n// chunk returns chunk i','''if n>len(data){serialExtra.Add(int64(n-len(data)));serialJoined.Add(1)}
 return buf[:n:n]
}
// chunk returns chunk i''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('ts := httptest.NewServer(handler)', '''var active sync.WaitGroup
 if packedPolicy!="both" && packedPolicy!="ready" && packedPolicy!="serial" && packedPolicy!="base"{t.Fatal("invalid control")}
 ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 active.Add(1);defer active.Done();handler.ServeHTTP(w,r)
 }))''')
sub('before := current()', '''serialExtra.Store(0);serialJoined.Store(0);pipeExtra.Store(0);pipeJoined.Store(0)
 before:=current()''')
sub('bg.Wait()', '''bg.Wait();active.Wait()
 if l.s.pipeStreams.Load()!=0 || authLongHeld.Load()!=0 {t.Fatal("unsettled readers")}''')
sub('after := current()', '''after:=current()
 fmt.Printf("packed=%s mode=%s serialB=%d serialN=%d readyB=%d readyN=%d\\n",spec,packedPolicy,serialExtra.Load(),serialJoined.Load(),pipeExtra.Load(),pipeJoined.Load())''')
(out/'lab.go').write_text(s)
