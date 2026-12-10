from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'recovery-df67/src/zeros3.go').read_text()
k='func (s *Store) loadRepRoot(manifestUUID string) (*repRoot, error) {'
assert s.count(k)==1
a=s.index(k);b=s.index('\n}',a)+2
f=s[a:b]
needle='data, err := io.ReadAll(io.LimitReader(f, repMaxRootSize+1))'
assert f.count(needle)==1
f=f.replace(needle,'''var data []byte
 if ma1143Reserve.Load()&&info.Size()>=4096&&info.Size()<=4<<20{data,err=ma1143ReadKnown(f,info.Size(),repMaxRootSize+1)}else{
  data,err=io.ReadAll(io.LimitReader(f,repMaxRootSize+1))
 }''',1)
helper='''// Read at most limit bytes, reserving one byte beyond the observed descriptor
// size to distinguish EOF from a file which grew. Growth keeps the old cap.
func ma1143ReadKnown(r io.Reader, size, limit int64) ([]byte,error){
 data:=make([]byte,size+1)
 n:=0
 for n<len(data){
  got,err:=r.Read(data[n:])
  n+=got
  if err==io.EOF{return data[:n],nil}
  if err!=nil{return nil,err}
 }
 if int64(n)==limit{return data,nil}
 tail,err:=io.ReadAll(io.LimitReader(r,limit-int64(n)))
 if err!=nil{return nil,err}
 return append(data,tail...),nil
}
'''
(p/'src/zeros3.go').write_text(s[:a]+f+'\n\n'+helper+s[b:])
t=(r/'ma1142/receipt_test.go').read_text()
a=t.index('type ma1142Case');b=t.index('func TestMA1142ColdSignedRootFanout')
t=t[a:b].replace('ma1142','ma1143')
(p/'src/ma1143_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"fmt";"io";"errors";"runtime";"sync/atomic";"syscall";"testing")\n'+t+(p/'bench.go.txt').read_text())
