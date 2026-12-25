package main
import("bytes";"crypto/sha256";"fmt";"io";"os";"runtime";"syscall";"testing";"time")
var volumeBorrow603 bool
func cpu603()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestBacklogVolumeBorrow603(t *testing.T){
 // Construct the declared mixed volume from exact genuine source bytes, repeated only to size.
 paths:=[]string{"/tmp/zs-ts528-corpus/4.3.3.tgz","/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-ts528-corpus/4.0.8.tgz"}
 var seed []byte;for _,p:=range paths{b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};seed=append(seed,b...)}
 size:=volStageBytes+4096
 body:=make([]byte,size);for off:=0;off<len(body);{off+=copy(body[off:],seed)}
 seed=nil
 source:=sha256.Sum256(body);t.Logf("source logical=%d sha=%x stage=%d",len(body),source,volStageBytes)
 for _,block:=range []int{4096,65536}{var stockStats [2][4]int64;haveStock:=false;for _,arm:=range []int{0,1,1,0}{t.Run(fmt.Sprintf("block%d-arm%d",block,arm),func(t *testing.T){
 volumeBorrow603=arm==1;dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
 r,e:=s.VolumeCreate(size,VolumeGeometry{Block:block});if e!=nil{t.Fatal(e)}
 var roots []uint64;var hashes [][32]byte
 for round:=0;round<2;round++{
  w,e:=s.VolumeOpenWriter(r.Volume,r.Gen);if e!=nil{t.Fatal(e)}
  input:=bytes.Clone(body);if round==1{for i:=4096;i<len(input);i+=1<<20{input[i]^=1}} // controlled sparse edits
  expected:=sha256.Sum256(input)
  runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);start,cpu:=time.Now(),cpu603()
  n,e:=w.WriteAt(input,0);runtime.ReadMemStats(&m1);spent,wall:=cpu603()-cpu,time.Since(start)
  if e!=nil||n!=len(input){t.Fatal("write",n,e)};if w.borrowed603||len(w.dirty)!=1{t.Fatal("stage lifetime / tail",w.borrowed603,len(w.dirty))}
  // Caller is now allowed to reuse its buffer. Stage content must be independently owned.
  clear(input);input=nil
  h:=sha256.New();p:=make([]byte,64<<10);for off:=int64(0);off<size;{k:=int(min(int64(len(p)),size-off));n,e:=w.ReadAt(p[:k],off);if e!=nil||n!=k{t.Fatal("working read",e,n)};h.Write(p[:k]);off+=int64(k)}
  if !bytes.Equal(h.Sum(nil),expected[:]){t.Fatal("working generation after caller reuse")}
  r,e=w.Commit();if e!=nil{t.Fatal(e)};stats:=w.LastCommit();if e=w.Close();e!=nil{t.Fatal(e)}
  roots=append(roots,r.Gen);hashes=append(hashes,expected);v:=[4]int64{stats.DataBlocks,stats.Unchanged,stats.BlocksNew,stats.BlockBytes};if !haveStock{stockStats[round]=v}else if stockStats[round]!=v{t.Fatal("native stage price / accounting differs",stockStats[round],v)}
  t.Logf("block=%d arm=%d round=%d write_alloc=%d allocs=%d cpu=%s wall=%s data_blocks=%d unchanged=%d blocks_new=%d block_bytes=%d gen=%d sha=%x",block,arm,round,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,spent,wall,stats.DataBlocks,stats.Unchanged,stats.BlocksNew,stats.BlockBytes,r.Gen,expected)
 }
 haveStock=true;if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
 for i,g:=range roots{rd,e:=s.VolumeOpenReader(r.Volume,g);if e!=nil{t.Fatal(e)};h:=sha256.New();buf:=make([]byte,64<<10);for off:=int64(0);off<size;{n:=int(min(int64(len(buf)),size-off));k,e:=rd.ReadAt(buf[:n],off);if (e!=nil&&e!=io.EOF)||k!=n{t.Fatal("committed read",e,k)};h.Write(buf[:n]);off+=int64(k)};if !bytes.Equal(h.Sum(nil),hashes[i][:]){t.Fatal("committed exact")};rd.Close()}
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("deep",e,vr.Issues)}
 })}}
 volumeBorrow603=false
}
