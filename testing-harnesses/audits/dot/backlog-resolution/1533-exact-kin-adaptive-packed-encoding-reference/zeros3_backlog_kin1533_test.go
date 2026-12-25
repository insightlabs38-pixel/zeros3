package main
import("bufio";"crypto/sha256";"encoding/binary";"io";"maps";"math/bits";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"testing";"time")
type adaptive1533 struct{off []uint64;mode []byte;ordBits uint;file *os.File;size,meta int64}
func buildAdaptive1533(t *testing.T,path string,rs []kinSketch)*adaptive1533{
 ordBits:=uint(max(1,bits.Len(uint(len(rs)-1))));if ordBits+shift1527>64{t.Fatal("geometry")};mask:=uint64(1)<<ordBits-1
 cnt:=make([]uint64,buckets1527+1);for _,k:=range rs{for _,f:=range k.fps{cnt[(f>>shift1527)+1]++}};for i:=1;i<len(cnt);i++{cnt[i]+=cnt[i-1]}
 next:=slices.Clone(cnt[:buckets1527]);packed:=make([]uint64,cnt[buckets1527]);for i,k:=range rs{for _,f:=range k.fps{p:=f>>shift1527;packed[next[p]]=(f&((1<<shift1527)-1))<<ordBits|uint64(i);next[p]++}}
 off:=make([]uint64,buckets1527+1);mode:=make([]byte,buckets1527);headerLen:=len(off)*8+len(mode)+1
 f,e:=os.Create(path);if e!=nil{t.Fatal(e)};if _,e=f.Write(make([]byte,headerLen));e!=nil{t.Fatal(e)}
 bw:=bufio.NewWriterSize(f,1<<20);for _,r:=range rs{if _,e=bw.Write(r.sha[:]);e!=nil{t.Fatal(e)};if e=bw.WriteByte(r.lvl);e!=nil{t.Fatal(e)}}
 var grouped,delta []byte;var body uint64
 for p:=0;p<buckets1527;p++{
  off[p]=body;row:=packed[cnt[p]:cnt[p+1]];slices.Sort(row);grouped=grouped[:0];delta=delta[:0]
  var prevWord uint64;for _,r:=range row{delta=binary.AppendUvarint(delta,r-prevWord);prevWord=r}
  last:=uint64(p)<<shift1527;for i:=0;i<len(row);{
   key:=row[i]>>ordBits;f:=uint64(p)<<shift1527|key;j:=i+1;for j<len(row)&&row[j]>>ordBits==key{j++}
   grouped=binary.AppendUvarint(grouped,f-last);grouped=binary.AppendUvarint(grouped,uint64(j-i));last=f
   var prev uint64;for _,r:=range row[i:j]{id:=r&mask;grouped=binary.AppendUvarint(grouped,id-prev);prev=id};i=j
  }
  b:=grouped;if len(delta)<len(grouped){mode[p]=1;b=delta}
  if _,e=bw.Write(b);e!=nil{t.Fatal(e)};body+=uint64(len(b))
 }
 off[buckets1527]=body;if e=bw.Flush();e!=nil{t.Fatal(e)};if _,e=f.Seek(0,io.SeekStart);e!=nil{t.Fatal(e)}
 var head []byte;for _,x:=range off{head=binary.LittleEndian.AppendUint64(head,x)};head=append(head,mode...);head=append(head,byte(ordBits));if len(head)!=headerLen{t.Fatal("header")};if _,e=f.Write(head);e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 f,e=os.Open(path);if e!=nil{t.Fatal(e)};meta:=int64(headerLen+33*len(rs));return &adaptive1533{off,mode,ordBits,f,meta+int64(body),meta}
}
func queryAdaptive1533(t *testing.T,iv *adaptive1533,at,rs []kinSketch)(map[[2]int32]int64,int64,int){
 j:=newKinJoin(at);used:=map[uint64]bool{};for f:=range j.post{used[f>>shift1527]=true};cnt:=map[[2]int32]int32{};pages:=map[int64]bool{};var read int64;var buf []byte;mask:=uint64(1)<<iv.ordBits-1
 add:=func(id uint64,f uint64){if id>=uint64(len(rs)){t.Fatal("ordinal")};for _,a:=range j.post[f]{cnt[[2]int32{a,int32(id)}]++}}
 for k:=range used{
  start,end:=iv.off[k],iv.off[k+1];if start==end{continue};n:=int(end-start);if cap(buf)<n{buf=make([]byte,n)}else{buf=buf[:n]}
  if _,e:=iv.file.ReadAt(buf,iv.meta+int64(start));e!=nil{t.Fatal(e)};read+=int64(n);for p:=(iv.meta+int64(start))/4096;p<=(iv.meta+int64(end)-1)/4096;p++{pages[p]=true}
  b:=buf
  if iv.mode[k]==1{
   var word uint64;for len(b)>0{d,z:=binary.Uvarint(b);if z<=0{t.Fatal("word")};b=b[z:];word+=d;add(word&mask,k<<shift1527|word>>iv.ordBits)}
  }else{
   f:=k<<shift1527;for len(b)>0{d,z:=binary.Uvarint(b);if z<=0{t.Fatal("key")};b=b[z:];f+=d;n,z:=binary.Uvarint(b);if z<=0{t.Fatal("count")};b=b[z:];var id uint64;for i:=uint64(0);i<n;i++{v,z:=binary.Uvarint(b);if z<=0{t.Fatal("ordinal")};b=b[z:];id+=v;add(id,f)}}
  }
 }
 out:=map[[2]int32]int64{};for k,n:=range cnt{if n>=kinShared{out[k]=int64(n)<<min(max(at[k[0]].lvl,rs[k[1]].lvl),48)}}
 return out,read,len(pages)
}
func TestBacklogKinAdaptivePosting1533(t *testing.T){
 for _,co:=range []struct{name string;cluster bool}{{"uniform",false},{"clustered",true}}{
  t.Run(co.name,func(t *testing.T){
   const n=120000;rs:=make([]kinSketch,n);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,n/16+1)
   if co.cluster{for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}}
   for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};if co.cluster{k.fps=append(k.fps,clusters[i/16]...)};for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
   at:=make([]kinSketch,8);for i:=range at{k:=rs[(i*7919)%len(rs)];k.fps=append([]uint64(nil),k.fps...);for j:=0;j<len(k.fps)/4;j++{k.fps[j]^=1<<25};at[i]=k}
   dir:=t.TempDir();var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);st:=time.Now();base:=buildPackedInv1530(t,filepath.Join(dir,"grouped"),rs);dt:=time.Since(st);runtime.ReadMemStats(&b);defer base.file.Close();want,br,bp:=scoreInv1527(t,base,at,rs)
   t.Logf("kin1533 cohort=%s arm=grouped bytes=%d build_ms=%d build_alloc=%d read=%d pages_upper=%d",co.name,base.size,dt.Milliseconds(),b.TotalAlloc-a.TotalAlloc,br,bp)
   runtime.GC();runtime.ReadMemStats(&a);st=time.Now();iv:=buildAdaptive1533(t,filepath.Join(dir,"adaptive"),rs);dt=time.Since(st);runtime.ReadMemStats(&b);defer iv.file.Close();got,rd,pg:=queryAdaptive1533(t,iv,at,rs);if !maps.Equal(want,got){t.Fatal("exact adaptive coverage")}
   modes:=0;for _,m:=range iv.mode{if m==1{modes++}}
   t.Logf("kin1533 cohort=%s arm=adaptive bytes=%d build_ms=%d build_alloc=%d read=%d unique_pages=%d packed_buckets=%d scores=%d",co.name,iv.size,dt.Milliseconds(),b.TotalAlloc-a.TotalAlloc,rd,pg,modes,len(got))
   for rep:=0;rep<3;rep++{arms:=[]bool{false,true};if rep&1!=0{slices.Reverse(arms)};for _,ad:=range arms{runtime.GC();runtime.ReadMemStats(&a);st=time.Now();var g map[[2]int32]int64;if ad{g,_,_=queryAdaptive1533(t,iv,at,rs)}else{g,_,_=scoreInv1527(t,base,at,rs)};dt=time.Since(st);runtime.ReadMemStats(&b);if !maps.Equal(want,g){t.Fatal("exact")};t.Logf("kin1533 timing cohort=%s adaptive=%t rep=%d ns=%d alloc=%d",co.name,ad,rep,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)}}
  })
 }
}
