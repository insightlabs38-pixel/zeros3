package main
import("bytes";"compress/gzip";"crypto/sha256";"fmt";"io";"math/rand";"os";"reflect";"runtime";"testing";"time")
func TestBacklogNativeAnchorPageOccupancy2385(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 root:="/workspace/scratch/59970b1bf780/"
 files:=[]struct{name,path string}{{"go","/tmp/zs-base231/zeros3.go"},{"elf",root+"zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile"},{"apk",root+"zs-study2023-inputs/loop-2.3.2-release.apk"},{"dex",root+"zs-study2023-inputs/v2.3.2-classes.dex"},{"django","/tmp/zs-resume/studies/2329/large-events.jsonl"},{"fashion",root+"zs-fashion2350/t10k-images-idx3-ubyte.gz"},{"synthetic",""}}
 for _,f:=range files{
  var raw []byte;var e error
  if f.path==""{u:=make([]byte,71);for i:=range u{u[i]=byte(i)};raw=bytes.Repeat(u,((2<<20)+70)/71);raw=raw[:2<<20]}else{raw,e=os.ReadFile(f.path);must(e);if f.name=="fashion"{z,e:=gzip.NewReader(bytes.NewReader(raw));must(e);raw,e=io.ReadAll(z);must(e);must(z.Close())}}
  sourceSHA:=sha256.Sum256(raw);at:=max(0,(len(raw)-(2<<20))/2);b:=raw[at:min(len(raw),at+(2<<20))];sampleSHA:=sha256.Sum256(b)
  for _,stepped:=range []bool{false,true}{
   p:=dwDcoreDefaultParams();if stepped{p.Step=dwDcoreStep;p.Window=dwDcoreStepWindow}
   x,e:=dwDcoreBuildIndex([][]byte{b},p);must(e)
   pages:=make([]*[512]uint64,(len(x.table)+511)/512);used,words:=0,0
   for i,v:=range x.table{if v==0{continue};j:=i/512;if pages[j]==nil{pages[j]=new([512]uint64);used++};pages[j][i%512]=v;words++}
   if words!=x.Anchors{t.Fatal("actual occupied word count",words,x.Anchors)}
   read:=func(i uint64)uint64{if z:=pages[i>>9];z!=nil{return z[i&511]};return 0}
   for i,v:=range x.table{if read(uint64(i))!=v{t.Fatal("exact sparse backing view")}}
   // Complete native ordered program unaffected by merely changing physical representation in reference.
   target:=bytes.Clone(b[len(b)/5:min(len(b),len(b)/5+(64<<10))]);for i:=0;i<len(target);i+=4096{target[i]^=1}
   a:=x.Match(target);y:=*x;y.table=make([]uint64,len(x.table));for i:=range y.table{y.table[i]=read(uint64(i))};if !reflect.DeepEqual(a,y.Match(target)){t.Fatal("exact reconstructed match")}
   rng:=rand.New(rand.NewSource(2385));slots:=make([]uint64,65536)
   for i:=range slots{if i%2==0{j:=rng.Intn(len(b)-p.Window+1);h:=dwDcore_rollInit(b[j:j+p.Window]);slots[i]=dwDcore_mix64(h)>>x.tshift}else{slots[i]=rng.Uint64()&x.tmask}}
   var wantSum uint64
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;start:=time.Now();var sum uint64
    for range 4{for _,k:=range slots{for i:=0;i<p.MaxProbe;i++{slot:=(k+uint64(i))&x.tmask;var v uint64;if arm==0{v=x.table[slot]}else{v=read(slot)};sum+=v;if v==0{break}}}}
    if rep==0&&j==0{wantSum=sum}else if sum!=wantSum{t.Fatal("exact probe word stream")};t.Logf("family=%s stepped=%t arm=%d rep=%d source_sha=%x sample_sha=%x table_words=%d occupied=%d mapped_pages=%d dense_bytes=%d sparse_bytes=%d bloom_bytes=%d accepted=%d dropped=%d match_ops=%d probe_sum=%d wall=%s",f.name,stepped,arm,rep,sourceSHA,sampleSHA,len(x.table),words,used,len(x.table)*8,len(pages)*8+used*4096,len(x.bloom)*8,x.Anchors,x.Dropped,len(a),sum,time.Since(start));runtime.KeepAlive(pages)
   }}
  }
 }
}
