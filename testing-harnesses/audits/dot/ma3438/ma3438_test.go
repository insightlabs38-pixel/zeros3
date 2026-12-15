package main
import(
 "bytes"
 "crypto/sha256"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "syscall"
 "time"
)
type ma3438BadTail struct{}
func(ma3438BadTail)Read([]byte)(int,error){return 0,io.ErrUnexpectedEOF}

func ma3438Digest(t *testing.T,r io.Reader)[32]byte{
 t.Helper()
 h:=sha256.New();_,e:=io.Copy(h,r);mustOK(t,e)
 return [32]byte(h.Sum(nil))
}
func ma3438FileDigest(t *testing.T,p string)[32]byte{
 t.Helper()
 f,e:=os.Open(p);mustOK(t,e);defer f.Close()
 return ma3438Digest(t,f)
}
func TestMA3438OwnerQuarantinePrice(t *testing.T){
 useProductionLayout(t);df56Writer(t,true);defer ma3438Stream.Store(false)
 root,durable,want,s:=df56Populate(t,3438)
 orig:=df56Image(t,root,-1)
 mustOK(t,s.Close())
 original:=df56Read(t,filepath.Join(orig,"journal","visibility.log"))
 sizes,rounds:=[]int64{4096,1<<20,32<<20},3
 if os.Getenv("MA3438_RACE")=="1"{sizes,rounds=[]int64{4096,1<<20,4<<20},1}
 for _,size:=range sizes{
  for round:=0;round<rounds;round++{
   for _,arm:=range []int{round%2,1-round%2}{
    t.Run(fmt.Sprintf("%d/%d/%d",size,round,arm),func(t *testing.T){
      d:=df56Image(t,orig,durable)
      p:=filepath.Join(d,"journal","visibility.log")
      f,e:=os.OpenFile(p,os.O_RDWR,0);mustOK(t,e)
      mustOK(t,f.Truncate(durable+size))
      payload:=genRandomBytes(int64(343800+size),min(int(size),4096))
      _,e=f.WriteAt(payload,durable+size-int64(len(payload)));mustOK(t,e);mustOK(t,f.Sync())
      digest:=ma3438Digest(t,io.NewSectionReader(f,durable,size))
      input,e:=f.Stat();mustOK(t,e)
      srcBlocks:=input.Sys().(*syscall.Stat_t).Blocks*512
      mustOK(t,f.Close())
      ma3438Stream.Store(arm!=0)
      runtime.GC()
      var a,b runtime.MemStats;runtime.ReadMemStats(&a);begin:=time.Now()
      o,e:=OpenStore(d);mustOK(t,e)
      ns:=time.Since(begin).Nanoseconds();runtime.ReadMemStats(&b)
      defer o.Close()
      if o.txnRedone==0{t.Fatal("needed an actual owner redo")}
      if got:=df56Read(t,p);!bytes.Equal(got,original){t.Fatal("journal differs from exact original")}
      paths,e:=filepath.Glob(filepath.Join(d,"journal","quarantine","txn-redo-*","visibility.tail"));mustOK(t,e)
      if len(paths)!=1{t.Fatalf("want one retained immutable tail, got %v",paths)}
      st,e:=os.Stat(paths[0]);mustOK(t,e)
      if st.Size()!=size||ma3438FileDigest(t,paths[0])!=digest{t.Fatal("quarantined suffix bytes or length differ")}
      for k,body:=range want{
        _,got,e:=o.GetObject("b",k)
        if body==nil {if e==nil{t.Fatal("restored deleted object")};continue}
        mustOK(t,e);if !bytes.Equal(got,body){t.Fatal("returned content differs")}
      }
      if v,e:=o.Verify(true);e!=nil||!v.OK(){t.Fatalf("deep verify: %v %v",e,v.Issues)}
      t.Logf("MA3438 sample tail=%d round=%d mode=%d ns=%d bytes=%d allocs=%d srcBlocks=%d quarantineBlocks=%d",size,round,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,srcBlocks,st.Sys().(*syscall.Stat_t).Blocks*512)
    })
   }
  }
 }
 t.Log("MA3438 exact: restored visibility, all object bodies and same quarantine bytes")
}

func TestMA3438CopyReadFailure(t *testing.T){
 d:=t.TempDir();p:=filepath.Join(d,"visibility.tail")
 err:=ma3438WriteQuarantine(d,p,io.MultiReader(bytes.NewReader([]byte("prefix")),ma3438BadTail{}))
 if !errors.Is(err,io.ErrUnexpectedEOF){t.Fatalf("read cause lost: %v",err)}
 files,e:=os.ReadDir(d);mustOK(t,e)
 if len(files)!=0{t.Fatal("failed copy published or leaked temp data")}
 t.Log("MA3438 exact: short read failure does not publish the partial stage")
}
