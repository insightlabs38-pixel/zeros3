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

func TestMA4598VerifyCopyScratch(t *testing.T){
 root:=filepath.Join(runtime.GOROOT(),"src","crypto")
 dest:=t.TempDir()
 img:=filepath.Join(dest,backupImageDir)
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 must(os.Mkdir(img,0700))
 var inv bytes.Buffer
 inv.WriteString(backupInventoryHeader)
 n,size:=0,0
 first:=""
 var firstBytes []byte
 must(filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if p==root||n>=512{return nil}
  rel,e:=filepath.Rel(root,p);if e!=nil{return e}
  q:=filepath.Join(img,rel)
  if d.IsDir(){
   if e=os.Mkdir(q,0700);e!=nil{return e}
   _,e=fmt.Fprintf(&inv,"dir 0 %s\n",rel)
   return e
  }
  if !d.Type().IsRegular()||filepath.Ext(p)!=".go"{return nil}
  body,e:=os.ReadFile(p);if e!=nil{return e}
  if len(body)>256<<10{return nil}
  if e=os.WriteFile(q,body,0600);e!=nil{return e}
  if first==""&&len(body)>0{first=q;firstBytes=bytes.Clone(body)}
  n++;size+=len(body)
  _,e=fmt.Fprintf(&inv,"%x %d %s\n",sha256.Sum256(body),len(body),rel)
  return e
 }))
 if n<384||first==""{t.Fatal("missing measured fixture",n)}
 // A sparse artifact still verifies every logical byte.
 f,e:=os.OpenFile(filepath.Join(img,"zz-sparse"),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);must(e)
 const sparse=8<<20
 must(f.Truncate(sparse));must(f.Close())
 fmt.Fprintf(&inv,"%x %d zz-sparse\n",sha256.Sum256(make([]byte,sparse)),sparse)
 size+=sparse;n++
 must(os.WriteFile(filepath.Join(dest,backupInventoryName),inv.Bytes(),0600))
 check:=func()error{
  count,logical:=0,int64(0)
  e:=checkBackupImage(dest,func(l backupInventoryLine){count++;logical+=l.size})
  if e==nil&&(count!=n||logical!=int64(size)){t.Fatal("valid manifest coverage",count,logical)}
  return e
 }
 must(check())
 for r:=0;r<4;r++{
  runtime.GC()
  var a,b runtime.MemStats
  runtime.ReadMemStats(&a)
  now:=time.Now()
  must(check())
  span:=time.Since(now)
  runtime.ReadMemStats(&b)
  t.Logf("MA4598 valid_files=%d logical=%d alloc=%d mallocs=%d wall_us=%d",n,size,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,span.Microseconds())
 }
 firstBytes[0]^=1
 must(os.WriteFile(first,firstBytes,0600))
 if check()==nil{t.Fatal("independent digest comparison omitted")}
}
