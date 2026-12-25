package main
import(
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "fmt"
 "hash"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)
type repeat1033 struct{ seed []byte; at int; left int64}
func (r *repeat1033) Read(p []byte)(int,error){if r.left==0{return 0,io.EOF};p=p[:min(int64(len(p)),r.left)];written:=0;for written<len(p){n:=copy(p[written:],r.seed[r.at:]);r.at=(r.at+n)%len(r.seed);written+=n};r.left-=int64(written);return written,nil}
type sink1033 struct{limit,n,desc int64;sha hash.Hash;units [][]byte}
func(s *sink1033)Plain(p []byte)error{if int64(len(p))>s.limit-s.n{return fmt.Errorf("declared owned stress limit")};s.n+=int64(len(p));s.sha.Write(p);return nil}
func(s *sink1033)Unit(i int,b []byte)error{if i!=len(s.units)||i>=65536||len(b)>1<<20||int64(len(b))>32<<20-s.desc{return fmt.Errorf("recipe budget")};s.desc+=int64(len(b));s.units=append(s.units,bytes.Clone(b));return nil}
type count1033 struct{n int64; h hash.Hash}
func (c *count1033) Write(b []byte)(int,error){c.n+=int64(len(b));return c.h.Write(b)}
type result1033 struct{compressed,plain []byte;n int64;err error}
func TestBacklogLargeArchive1033(t *testing.T){
 root:=os.Getenv("ZEROS3_BACKLOG_1033_ROOT");var seed []byte
 for _,f:=range []string{"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt","elf116-corpus/rg-14.1.1.elf","dex111-corpus/kiss-228.dex"}{
  p,e:=os.ReadFile(filepath.Join(root,f));if e!=nil{t.Fatal(e)};n:=min(512<<10,len(p));off:=(len(p)-n)/3;seed=append(seed,p[off:off+n]...)
 }
 for _,n:=range []int64{16<<20,272<<20}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   pr,pw:=io.Pipe();result:=make(chan result1033,1)
   go func(){enc:=&count1033{h:sha256.New()};h:=sha256.New();w,e:=flate.NewWriter(io.MultiWriter(pw,enc),1);if e==nil{_,e=io.Copy(w,io.TeeReader(&repeat1033{seed:seed,left:n},h));ce:=w.Close();if e==nil{e=ce}};pw.CloseWithError(e);result<-result1033{enc.h.Sum(nil),h.Sum(nil),enc.n,e}}()
   runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);var peak atomic.Uint64;peak.Store(a.HeapAlloc);done:=make(chan struct{});stopped:=make(chan struct{})
   go func(){defer close(stopped);ticker:=time.NewTicker(20*time.Millisecond);defer ticker.Stop();for{select{case<-done:return;case<-ticker.C:var m runtime.MemStats;runtime.ReadMemStats(&m);for old:=peak.Load();m.HeapAlloc>old;old=peak.Load(){if peak.CompareAndSwap(old,m.HeapAlloc){break}}}}}()
   sink:=&sink1033{limit:n,sha:sha256.New()};st:=time.Now()
   stats,_,e:=repIREncodeStream(pr,repIRStreamConfig{Target:64<<10,Profile:repIRAutoProfile,Mode:"fast",Workers:1,ProbeFirst:1,ProbeEvery:256},sink)
   encode:=time.Since(st);pr.Close();src:=<-result
   if e!=nil||src.err!=nil{close(done);<-stopped;t.Fatal("bounded owned analysis",e,src.err)}
   if sink.n!=n||stats.PlainLen!=n||stats.StreamLen!=src.n||!bytes.Equal(sink.sha.Sum(nil),src.plain){close(done);<-stopped;t.Fatal("raw proof")}
   out:=&count1033{h:sha256.New()};st=time.Now()
   e=repIRReconstructStream(out,stats.Skeleton,func(i int)([]byte,error){if i<0||i>=len(sink.units){return nil,fmt.Errorf("unit bounds")};return sink.units[i],nil},&repeat1033{seed:seed,left:n},repIRStreamDecodeOptions{Workers:1})
   decode:=time.Since(st);close(done);<-stopped;runtime.ReadMemStats(&z)
   if e!=nil||out.n!=src.n||!bytes.Equal(out.h.Sum(nil),src.compressed){t.Fatal("exact complete compressed reconstruction",e,out.n,src.n)}
   t.Logf("largearchive1033 logical=%d compressed=%d units=%d blocks=%d unit_bytes=%d skeleton=%d index=%d ring=%d encode_ns=%d reconstruct_ns=%d heap_start=%d heap_peak_sampled=%d alloc=%d compressed_sha=%x plain_sha=%x",n,src.n,stats.Units,stats.Blocks,sink.desc,len(stats.Skeleton),len(stats.RangeIndexData),stats.RingBytes,encode.Nanoseconds(),decode.Nanoseconds(),a.HeapAlloc,peak.Load(),z.TotalAlloc-a.TotalAlloc,src.compressed,src.plain)
  })
 }
}
