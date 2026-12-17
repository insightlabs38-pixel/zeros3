package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io/fs"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

func TestMA4574InventoryPathOwnership(t *testing.T){
 root:=filepath.Join(runtime.GOROOT(),"src")
 var input bytes.Buffer
 input.WriteString(backupInventoryHeader)
 want:=make([]string,0,8192)
 sizes:=make([]int64,0,8192)
 sums:=make([][32]byte,0,8192)
 var prev string
 e:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if d.IsDir()||len(want)==cap(want){return nil}
  rel,e:=filepath.Rel(root,p);if e!=nil{return e}
  if !backupPathOK(rel){return nil}
  if prev!=""&&backupPathCompare(prev,rel)>=0{t.Fatal("fixture order",prev,rel)}
  prev=rel
  // Actual file names and lengths; content-derived fixture hashes.
  data,e:=os.ReadFile(p);if e!=nil{return e}
  sum:=sha256.Sum256(data)
  fmt.Fprintf(&input,"%x %d %s\n",sum,len(data),rel)
  want=append(want,rel);sizes=append(sizes,int64(len(data)));sums=append(sums,sum)
  return nil
 })
 if e!=nil||len(want)!=8192{t.Fatal("fixture",len(want),e)}
 home:=t.TempDir()
 p:=filepath.Join(home,"inventory")
 if e=os.WriteFile(p,input.Bytes(),0600);e!=nil{t.Fatal(e)}
 hash:=sha256.Sum256(input.Bytes())
 consume:=func(hold []string)[]string{
  row:=0
  got,n,e:=readBackupInventory(p,func(l backupInventoryLine)error{
   if row>=len(want)||l.dir||l.path!=want[row]||l.size!=sizes[row]||l.sum!=sums[row]{t.Fatal("different decoded row",row,l)}
   if hold!=nil{hold=append(hold,l.path)}
   row++
   return nil
  })
  if e!=nil||row!=len(want)||got!=hash||n!=int64(input.Len()){t.Fatal("inventory proof",e,row,n)}
  return hold
 }
 consume(nil)
 for r:=0;r<4;r++{
  runtime.GC()
  var a,b,c runtime.MemStats
  runtime.ReadMemStats(&a)
  beg:=time.Now()
  hold:=consume(make([]string,0,len(want)))
  dt:=time.Since(beg)
  runtime.ReadMemStats(&b)
  runtime.GC()
  runtime.ReadMemStats(&c)
  t.Logf("MA4574 pass=%d exact_paths=%d inventory=%d alloc=%d retained_delta=%d wall_us=%d",r,len(hold),input.Len(),b.TotalAlloc-a.TotalAlloc,int64(c.HeapAlloc)-int64(a.HeapAlloc),dt.Microseconds())
  runtime.KeepAlive(hold)
 }
 for i,form:=range []string{"-0","+0","00","01","+12","-12","1_2","9223372036854775808","", " 12"}{
  q:=filepath.Join(home,fmt.Sprintf("canonical-%d",i))
  line:=fmt.Sprintf("%s%x %s good\n",backupInventoryHeader,sha256.Sum256(nil),form)
  if e=os.WriteFile(q,[]byte(line),0600);e!=nil{t.Fatal(e)}
  if _,_,e=readBackupInventory(q,func(backupInventoryLine)error{return nil});e==nil{t.Fatal("accepted noncanonical number",form)}
 }
}
