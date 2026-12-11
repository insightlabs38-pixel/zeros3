from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1263/src/ma1263_test.go').read_text().replace('ma1263','ma1272').replace('MA1263','MA1272')
a=s.index('func TestMA1272LoopbackOrigin')
b=s.index('func TestMA1272ClientAllocation',a)
header='''package main
import (
 "bufio"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "runtime"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)
'''
(p/'src/ma1272_test.go').write_text(header+s[a:b]+(p/'receipt_body.go.txt').read_text())
(p/'src/ma1272_body_test.go').write_text((p.parent/'ma1262/body.go').read_text().replace('package bodytest','package main',1))
