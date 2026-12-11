from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1257/src/zeros3.go').read_text()
a=s.index('func (s *Store) offloadObject(')
b=s.index('\nfunc ',a+8)
r=s[a:b]
x='io.NewSectionReader(f, 0, m.info.size)'
assert r.count(x)==1
r=r.replace(x,'io.NewSectionReader(ma1261At{ReaderAt:f}, 0, m.info.size)')
x='if len(g) == 1 && size > 0 && size <= remotePartBytes {'
assert r.count(x)==1
r=r.replace(x,'if ma1261Enabled.Load() && len(g) == 1 && size > 0 && size <= remotePartBytes {')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
t=(p.parent/'ma1252/src/ma1252_test.go').read_text()
a=t.index('func TestMA1252LoopbackOrigin')
b=t.index('func TestMA1252ClientAllocation',a)
t=t[a:b].replace('1252','1261')
header='''package main
import(
 "bufio"
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http/httptest"
 "os"
 "os/exec"
 "runtime"
 "strings"
 "sync/atomic"
 "testing"
 "time"
)
var ma1261Source atomic.Int64
var ma1261Enabled atomic.Bool
type ma1261At struct{io.ReaderAt}
func(a ma1261At)ReadAt(p []byte,off int64)(int,error){n,e:=a.ReaderAt.ReadAt(p,off);ma1261Source.Add(int64(n));return n,e}
'''
helper=(p/'receipt_test.go.txt').read_text()
(p/'src/ma1261_test.go').write_text(header+t+helper)
