package main
import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"
)
type sample84 struct {stage string; n int; duration time.Duration}
var mu84 sync.Mutex
var samples84=make([]sample84,0,512)
func stage84(label string,n int,d time.Duration){
 mu84.Lock();samples84=append(samples84,sample84{label,n,d});mu84.Unlock()
}
func TestLR84StageProfile(t *testing.T){
 assets:=os.Getenv("LR84_INPUTS");if assets==""{t.Fatal("set inputs")}
 for _,p:=range strings.Split(assets,":"){
  raw,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
  raw=raw[:min(len(raw),8<<20)]
  for _,size:=range []int{640<<10,8<<20}{
   data:=raw[:min(size,len(raw))]
   f,e:=os.CreateTemp(t.TempDir(),"stage84-*");if e!=nil{t.Fatal(e)}
   mu84.Lock();samples84=samples84[:0];mu84.Unlock()
   w:=newPackWriter(f);w.Write(data)
   if e:=w.Flush();e!=nil{t.Fatal(e)}
   if w.Sum()!=sha256.Sum256(data){t.Fatal("candidate stage digest")}
   w.close()
   got,e:=os.ReadFile(f.Name());f.Close();if e!=nil||!bytes.Equal(data,got){t.Fatal("bytes",e)}
   for _,x:=range samples84{fmt.Printf("STAGE84\t%s\t%d\t%s\t%d\t%d\n",filepath.Base(p),len(data),x.stage,x.n,x.duration.Nanoseconds())}
  }
 }
}
