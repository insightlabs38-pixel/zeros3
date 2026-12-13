package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)

type ma2638Capture struct{
 body io.Reader
 size int64
 sum [32]byte
 stage int64
 close func()
}
func ma2638Buffer(path string)(ma2638Capture,error){
 b,e:=os.ReadFile(path)
 if e!=nil{return ma2638Capture{},e}
 return ma2638Capture{bytes.NewReader(b),int64(len(b)),sha256.Sum256(b),0,func(){}},nil
}
func ma2638Spool(path,work string)(out ma2638Capture,e error){
 src,e:=os.Open(path);if e!=nil{return out,e};defer src.Close()
 f,e:=os.CreateTemp(work,"capture-*");if e!=nil{return out,e}
 cleanup:=func(){f.Close();os.Remove(f.Name())}
 passed:=false
 defer func(){if !passed{cleanup()}}()
 h:=sha256.New()
 n,e:=io.CopyBuffer(io.MultiWriter(f,h),struct{io.Reader}{src},make([]byte,128<<10));if e!=nil{return out,e}
 var d [32]byte
 copy(d[:],h.Sum(nil))
 passed=true
 return ma2638Capture{io.NewSectionReader(f,0,n),n,d,n,cleanup},nil
}
func TestMA2638PlainFallbackCapture(t *testing.T){
 work:=t.TempDir()
 for _,logical:=range []string{"curl","cmake","cmake_expanded"}{
  path:=os.Getenv("MA2638_"+logical)
  f,e:=os.Open(path);if e!=nil{t.Fatal(e)}
  h:=sha256.New();n,e:=io.Copy(h,f);f.Close();if e!=nil{t.Fatal(e)}
  var want [32]byte;copy(want[:],h.Sum(nil))
  for rep:=range 7{for j:=range 3{
   arm:=(rep+j)%3
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   begin:=time.Now()
   var got ma2638Capture
   if arm==2 {got,e=ma2638Spool(path,work)}else{got,e=ma2638Buffer(path)}
   staged:=time.Since(begin)
   if e!=nil{t.Fatal(e)}
   recv:=sha256.New()
   used,e:=io.Copy(recv,got.body)
   elapsed:=time.Since(begin)
   got.close()
   runtime.ReadMemStats(&b)
   if e!=nil||got.size!=n||used!=n||got.sum!=want||!bytes.Equal(recv.Sum(nil),want[:]){t.Fatal("capture identity differs",logical,arm,e)}
   t.Logf("MA2638 case=%s size=%d rep=%d arm=%d allocated=%d staged=%d stage_ns=%d sink_ns=%d",logical,n,rep,arm,b.TotalAlloc-a.TotalAlloc,got.stage,staged.Nanoseconds(),elapsed.Nanoseconds())
  }}
 }
 if matches,e:=filepath.Glob(filepath.Join(work,"capture-*"));e!=nil||len(matches)!=0{t.Fatal("temporary body leaked",e,matches)}
 source:=filepath.Join(t.TempDir(),"mutable")
 data:=[]byte("original captured data")
 if e:=os.WriteFile(source,data,0600);e!=nil{t.Fatal(e)}
 capture,e:=ma2638Spool(source,work);if e!=nil{t.Fatal(e)}
 defer capture.close()
 if e:=os.WriteFile(source,[]byte("different bytes"),0600);e!=nil{t.Fatal(e)}
 got,e:=io.ReadAll(capture.body)
 if e!=nil||!bytes.Equal(got,data)||capture.sum!=sha256.Sum256(data){t.Fatal("capture changed after source rewrite",e)}
 if v,e:=ma2638Spool(source,filepath.Join(work,"missing"));e==nil{v.close();t.Fatal(fmt.Errorf("missing spool path did not fail"))}
}
