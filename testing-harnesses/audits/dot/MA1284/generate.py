from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1269/src/zeros3.go').read_text().replace('ma1269','ma1284')
for i in range(3):
 a='ma1284Times[%d] = time.Since(ma1284Start).Nanoseconds()'%i
 assert s.count(a)==1
 s=s.replace(a,a+'\n ma1284Mark(%d)'%i)
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1269/src/ma1269_test.go').read_text().replace('ma1269','ma1284').replace('MA1269','MA1284').replace('OffloadPhaseBreakdown','LiveLocalStorageReads')
t=t.replace('"net/http"','"net/http"\n"strconv"\n"syscall"\n"unsafe"')
source=(p.parent/'ma1276/cache.go').read_text()
helper=source[source.index('func must('):source.index('func main()')]
for a,b in [('must','ma1284Must'),('discard','ma1284Discard'),('resident','ma1284Resident'),('readBytes','ma1284ReadBytes')]:
 import re
 helper=re.sub(r'\b'+a+r'\b',b,helper)
helper=helper.replace('f.Fd(), 0, uintptr(n), adviseDontNeed','f.Fd(), 0, 0, adviseDontNeed')
helper+='''
var ma1284FD *os.File
var ma1284Size,ma1284Initial int
var ma1284Evict bool
var ma1284IO [5]int64
var ma1284BeforeUpload,ma1284AfterEviction int
func ma1284Mark(phase int){
 ma1284IO[phase+1]=ma1284ReadBytes()
 if phase==0{
  ma1284BeforeUpload=ma1284Resident(ma1284FD,ma1284Size)
  if ma1284Evict{ma1284Discard(ma1284FD,ma1284Size)}
  ma1284AfterEviction=ma1284Resident(ma1284FD,ma1284Size)
 }
}
'''
i=t.index('func TestMA1284LiveLocalStorageReads')
t=t[:i]+helper+t[i:]
t=t.replace('{"single-small", 1, 950 << 10}, {"single-wide", 1, 15 << 20}, {"single-wide-delayed", 1, 15 << 20}, {"bundle", 2, 1250 << 10}, {"multi", 1, 19 << 20},','{"single-resident",1,15<<20},{"single-cold",1,15<<20},{"single-evict",1,15<<20},')
a='ma1284Enabled.Store(mode == 1)'
assert t.count(a)==1
t=t.replace(a,'''var pack packInfo
       for _,q:=range s.packSnap().packs {if q.tier==tierCold{if pack.size!=0{t.Fatal("expected one cold pack")};pack=q}}
       if pack.size==0{t.Fatal("missing cold pack")}
       local,e:=os.Open(pack.path);mustOK(t,e);defer local.Close()
       ma1284FD,ma1284Size,ma1284Evict=local,int(pack.size),lane.name=="single-evict"
       if lane.name=="single-resident"{_,e=io.Copy(io.Discard,io.NewSectionReader(local,0,pack.size));mustOK(t,e)} else {
         ma1284Discard(local,int(pack.size))
       }
       ma1284Initial=ma1284Resident(local,int(pack.size))
       ma1284Enabled.Store(mode == 1)''')
a='q, e := s.remoteOffload(opt)'
assert t.count(a)==1
t=t.replace(a,'''ma1284IO=[5]int64{}
       ma1284IO[0]=ma1284ReadBytes()
       q, e := s.remoteOffload(opt)
       ma1284IO[4]=ma1284ReadBytes()''')
t=t.replace('publish=%d",','publish=%d pages=%d initial=%d before_upload=%d after_eviction=%d prep_read=%d send_read=%d verify_read=%d publish_read=%d",')
t=t.replace('elapsed.Nanoseconds()-ma1284Times[2])','elapsed.Nanoseconds()-ma1284Times[2], (ma1284Size+os.Getpagesize()-1)/os.Getpagesize(),ma1284Initial,ma1284BeforeUpload,ma1284AfterEviction,ma1284IO[1]-ma1284IO[0],ma1284IO[2]-ma1284IO[1],ma1284IO[3]-ma1284IO[2],ma1284IO[4]-ma1284IO[3])')
assert 'verify_read=%d' in t and 'ma1284Mark(2)' in s
(p/'src/ma1284_test.go').write_text(t)
