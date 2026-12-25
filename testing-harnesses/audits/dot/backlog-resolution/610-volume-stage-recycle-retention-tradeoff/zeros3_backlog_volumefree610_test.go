package main
import("bytes";"crypto/sha256";"fmt";"io";"os";"runtime";"syscall";"testing";"time")
var volumeFree610 int
func cpu610()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestBacklogVolumeFree610(t *testing.T){
 var seed []byte;for _,path:=range []string{"/tmp/zs-ts528-corpus/4.3.3.tgz","/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-ts528-corpus/4.0.8.tgz"}{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};seed=append(seed,b...)}
 size:=volStageBytes+4096;body:=make([]byte,size);for off:=0;off<len(body);{off+=copy(body[off:],seed)};seed=nil
 for _,block:=range []int{4096,65536}{for _,idle:=range []bool{false,true}{var stockStats [4][4]int64;haveStock:=false;for _,arm:=range []int{0,1,2}{t.Run(fmt.Sprintf("block%d-idle%v-arm%d",block,idle,arm),func(t *testing.T){
  volumeFree610=arm;dir:=t.TempDir();s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close();r,e:=s.VolumeCreate(size,VolumeGeometry{Block:block});if e!=nil{t.Fatal(e)}
  w,e:=s.VolumeOpenWriter(r.Volume,r.Gen);if e!=nil{t.Fatal(e)};defer w.Close()
  var roots []uint64;var hashes [][32]byte
  input:=bytes.Clone(body);runtime.GC()
  for round:=0;round<4;round++{if round>0{for i:=4096*round;i<len(input);i+=1<<20{input[i]^=byte(round)}}
   expected:=sha256.Sum256(input);var a,b,c runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu610(),time.Now();n,e:=w.WriteAt(input,0);if e!=nil||n!=len(input){t.Fatal("write",n,e)};r,e=w.Commit();if e!=nil{t.Fatal(e)};runtime.ReadMemStats(&b);spent,wall:=cpu610()-cpu,time.Since(start);stats:=w.LastCommit()
   roots=append(roots,r.Gen);hashes=append(hashes,expected);v:=[4]int64{stats.DataBlocks,stats.Unchanged,stats.BlocksNew,stats.BlockBytes};if !haveStock{stockStats[round]=v}else if stockStats[round]!=v{t.Fatal("native accounting differs",stockStats[round],v)}
   if idle{runtime.GC();runtime.GC()};runtime.ReadMemStats(&c)
   t.Logf("block=%d idle=%v arm=%d round=%d alloc=%d allocs=%d heap=%d cached_strong=%d gc=%d cpu=%s wall=%s unchanged=%d new_bytes=%d sha=%x",block,idle,arm,round,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,c.HeapAlloc,len(w.free)*block,c.NumGC-a.NumGC,spent,wall,stats.Unchanged,stats.BlockBytes,expected)
  }
  haveStock=true;if e=w.Close();e!=nil{t.Fatal(e)};if e=s.Close();e!=nil{t.Fatal(e)};s,e=OpenStore(dir);if e!=nil{t.Fatal(e)};defer s.Close()
  buf:=make([]byte,64<<10);for i,g:=range roots{rd,e:=s.VolumeOpenReader(r.Volume,g);if e!=nil{t.Fatal(e)};h:=sha256.New();for off:=int64(0);off<size;{n:=int(min(int64(len(buf)),size-off));k,e:=rd.ReadAt(buf[:n],off);if (e!=nil&&e!=io.EOF)||k!=n{t.Fatal("read",e,k)};h.Write(buf[:n]);off+=int64(k)};if !bytes.Equal(h.Sum(nil),hashes[i][:]){t.Fatal("exact retained generation")};rd.Close()}
  vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("deep",e,vr.Issues)}
 })}}}
 volumeFree610=0
}
