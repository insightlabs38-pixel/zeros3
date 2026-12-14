package main

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestMA3042SameOpenFile(t *testing.T){
 p:=filepath.Join(t.TempDir(),"sample.snap")
 old,next:=[]byte("old file content"),[]byte("new file content")
 if e:=os.WriteFile(p,old,0600);e!=nil{t.Fatal(e)}
 f,e:=os.Open(p);if e!=nil{t.Fatal(e)};defer f.Close()
 before,e:=f.Stat();if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(p+".next",next,0600);e!=nil{t.Fatal(e)}
 if e=os.Rename(p+".next",p);e!=nil{t.Fatal(e)}
 fresh,nfi,e:=ma3042ReadFrame(p,int64(len(next)))
 if e!=nil||!bytes.Equal(fresh,next)||os.SameFile(before,nfi){t.Fatalf("replacement %q %v",fresh,e)}
 data,e:=readBoundedOpenFile(f,before,int64(len(old)))
 if e!=nil||!bytes.Equal(data,old){t.Fatalf("original fd %q %v",data,e)}
 // The helper's limit+1 and zero-size behavior match the existing read.
 for _,l:=range []int64{0,1,int64(len(next)-1),int64(len(next)),int64(len(next)+1)}{
  x,e:=readBoundedFile(p,l);if e!=nil{t.Fatal(e)}
  y,_,e:=ma3042ReadFrame(p,l);if e!=nil||!bytes.Equal(x,y){t.Fatalf("bound %d %q %q %v",l,x,y,e)}
 }
 t.Log("MA3042 exact open inode and bounds=5")
}

func TestMA3042Signed(t *testing.T){
 ma3042SameHandle=true;defer func(){ma3042SameHandle=false}()
 TestFB02_SnapshotSessionDescribeEqualsFresh(t)
 TestFB02_SnapshotSessionCorruptDescriptor(t)
 TestFB02_SnapshotSessionDeletedMidRestore(t)
 TestFB02_SnapshotSessionRestoreDecodesOnce(t)
 TestFB02_SnapshotSessionOldServer(t)
 t.Log("MA3042 exact signed groups=5")
}

func TestMA3042ReadCost(t *testing.T){
 _,_,cfg,id,done:=fb02SnapshotFixture(t,12);defer done()
 for pair:=0;pair<9;pair++{
  for _,a:=range [2]bool{pair%2==0,pair%2!=0}{
   ma3042SameHandle=a
   start:=time.Now()
   for i:=0;i<16;i++{
    code,open:=fb02OpenSession(t,cfg,id)
    if code!=200||open.Entries!=12{t.Fatalf("%d %+v",code,open)}
    closeSnapshotSession(cfg,open.Session)
   }
   t.Logf("MA3042 timing arm=%t pair=%d wallns=%d signed=16",a,pair,time.Since(start).Nanoseconds())
  }
 }
 ma3042SameHandle=false
 t.Log("MA3042 exact signed session opens=288")
}

func TestMA3042Trace(t *testing.T){
 arm:=os.Getenv("MA3042_TRACE")
 if arm==""{t.Skip("trace arm uses a dedicated file")}
 file:=os.Getenv("MA3042_TRACE_FILE")
 want:=[]byte("snapshot bounded read proof")
 if e:=os.WriteFile(file,want,0600);e!=nil{t.Fatal(e)}
 for i:=0;i<32;i++ {
  var b []byte
  var e error
  switch arm {
  case "stock":
   if _,e=os.Stat(file);e==nil {b,e=readBoundedFile(file,1<<20)}
  case "same":
   b,_,e=ma3042ReadFrame(file,1<<20)
  default: t.Fatal(fmt.Errorf("bad arm: %s",arm))
  }
  if e!=nil||!bytes.Equal(b,want){t.Fatalf("%q %v",b,e)}
 }
}
