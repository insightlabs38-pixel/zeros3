from pathlib import Path
p=Path(__file__).resolve().parent
src=(p.parent/'ma1241/src/zeros3.go').read_text().replace('ma1241','ma1266')
(p/'src/zeros3.go').write_text(src)
s=(p.parent/'ma1241/src/ma1241_test.go').read_text().replace('ma1241','ma1266').replace('MA1241MixedScanStockAA','MA1266NativeIdleSlabs')
a=s.index('func TestMA1266NativeIdleSlabs')
b=s.index('	targets :=',a)
setup=s[a:b]
setup=setup.replace('for i := range 10 {','for i := range 16 {').replace('for i := range 3 {','for i := range 12 {')
setup=setup.replace('len(medium) < 10','len(medium) < 16').replace('len(wide) < 3','len(wide) < 12')
setup=setup.replace('origin := newDF22Remote(t)','origin := ma1266Origin(t)')
o=(p.parent/'ma1252/src/ma1252_test.go').read_text().replace('ma1252','ma1266').replace('MA1252','MA1266')
i=o.index('func TestMA1266LoopbackOrigin')
j=o.index('func TestMA1266ClientAllocation',i)
origin=o[i:j].replace('2*time.Minute','4*time.Minute')
header='''package main
import(
 "bufio"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "os/exec"
 "runtime"
 "runtime/debug"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
var ma1266Mode,ma1266Actual,ma1266ActualPeak atomic.Int64
func ma1266Peak(p *atomic.Int64,n int64){
 for a:=p.Load();n>a;a=p.Load(){if p.CompareAndSwap(a,n){return}}
}
type ma1266Pack struct{path string;size int64;sha [32]byte}
'''
(p/'src/ma1266_test.go').write_text(header+origin+setup+(p/'receipt_body.go.txt').read_text())
