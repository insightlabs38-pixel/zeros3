package main
import("bufio";"container/heap";"crypto/sha256";"encoding/binary";"fmt";"io";"maps";"math/rand/v2";"os";"path/filepath";"runtime";"testing";"time")
func merge1539(t *testing.T,path string,ins []input1537,prefix uint)*dyn1532{
 nb:=1<<prefix;shift:=uint(48)-prefix;off:=make([]uint64,nb+1);f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 if _,e=f.Write(make([]byte,len(off)*8));e!=nil{t.Fatal(e)}
 bw:=bufio.NewWriterSize(f,1<<20);meta:=int64(len(off)*8);var h heads1537;nextStart:=0
 for _,in:=range ins{
  if in.start!=nextStart{t.Fatal("noncontiguous global ordinals")};nextStart+=in.n
  localMeta:=int64(len(in.iv.off)*8);size:=int64(33*in.n);if localMeta+size!=in.iv.meta{t.Fatal("source meta geometry")}
  if k,e:=io.Copy(bw,io.NewSectionReader(in.iv.file,localMeta,size));e!=nil||k!=size{t.Fatal("source metadata copy",k,e)};meta+=size
  r:=&reader1537{iv:in.iv,r:bufio.NewReaderSize(io.NewSectionReader(in.iv.file,in.iv.meta,in.iv.size-in.iv.meta),32<<10),start:in.start,n:in.n}
  if r.advance(t){heap.Push(&h,r)}
 }
 group:=make([]*reader1537,0,len(ins));var body uint64;bucket:=0;var last uint64;var scratch [10]byte
 emit:=func(v uint64){b:=binary.AppendUvarint(scratch[:0],v);if _,e=bw.Write(b);e!=nil{t.Fatal(e)};body+=uint64(len(b))}
 for h.Len()>0{
  r:=heap.Pop(&h).(*reader1537);key:=r.key;group=append(group[:0],r);count:=r.count
  for h.Len()>0&&h[0].key==key{x:=heap.Pop(&h).(*reader1537);group=append(group,x);count+=x.count}
  p:=int(key>>shift);if p>=nb||p<bucket{t.Fatal("target bucket")}
  for bucket<p{bucket++;off[bucket]=body;last=uint64(bucket)<<shift}
  emit(key-last);emit(count);last=key;var globalPrev uint64
  for _,r:=range group{var local uint64
   for r.count>0{local+=r.read(t);if local>=uint64(r.n){t.Fatal("local ordinal")};global:=uint64(r.start)+local;if global<globalPrev{t.Fatal("global monotonicity")};emit(global-globalPrev);globalPrev=global;r.count--}
   if r.advance(t){heap.Push(&h,r)}
  }
 }
 for bucket<nb{bucket++;off[bucket]=body}
 if e=bw.Flush();e!=nil{t.Fatal(e)};if _,e=f.Seek(0,io.SeekStart);e!=nil{t.Fatal(e)}
 head:=make([]byte,0,len(off)*8);for _,x:=range off{head=binary.LittleEndian.AppendUint64(head,x)}
 if _,e=f.Write(head);e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)};f,e=os.Open(path);if e!=nil{t.Fatal(e)}
 return &dyn1532{off,f,meta+int64(body),meta,shift}
}
func TestBacklogKinSegmentMerge1539(t *testing.T){
 const baseN=120000;const per=64;const tailN=4096;rs:=make([]kinSketch,baseN+tailN);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,baseN/16+1)
 for i:=range clusters{for j:=0;j<40;j++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}
 for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};ci:=i/16;if i>=baseN{ci=(i*7919)%len(clusters)};k.fps=append(k.fps,clusters[ci]...);for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
 dir:=t.TempDir();base:=buildDynamicInv1532(t,filepath.Join(dir,"base"),rs[:baseN],16);defer base.file.Close();ins:=[]input1537{{base,baseN,0}};sourceBytes:=base.size
 for i:=0;i<64;i++{start:=baseN+i*per;end:=start+per;iv:=buildDynamicInv1532(t,filepath.Join(dir,fmt.Sprintf("tail-%02d",i)),rs[start:end],5);defer iv.file.Close();ins=append(ins,input1537{iv,per,start});sourceBytes+=iv.size
  if i+1!=16&&i+1!=64{continue}
  at:=make([]kinSketch,8);for j:=range at{k:=rs[(j*7919)%end];k.fps=append([]uint64(nil),k.fps...);for x:=0;x<len(k.fps)/4;x++{k.fps[x]^=1<<25};at[j]=k}
  var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);st:=time.Now();fullPath:=filepath.Join(dir,"rebuild");full:=buildDynamicInv1532(t,fullPath,rs[:end],16);dt:=time.Since(st);runtime.ReadMemStats(&b);want,_,_:=scoreDynamic1532(t,full,at,rs[:end]);sha:=sha1537(t,fullPath);t.Logf("kin1537 tails=%d arm=rebuild bytes=%d ns=%d alloc=%d scores=%d sha=%x",i+1,full.size,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,len(want),sha)
  for rep:=0;rep<8;rep++{runtime.GC();runtime.ReadMemStats(&a);st=time.Now();path:=filepath.Join(dir,"merged");arm:="stock";fn:=merge1537;if (rep/2+rep)%2==1{arm="reuse";fn=merge1539};m:=fn(t,path,ins,16);dt:=time.Since(st);runtime.ReadMemStats(&b);g,_,_:=scoreDynamic1532(t,m,at,rs[:end]);h:=sha1537(t,path);if !maps.Equal(want,g)||h!=sha||m.size!=full.size{t.Fatal("exact persisted merged bytes and coverage")};t.Logf("kin1539 tails=%d arm=%s rep=%d source_bytes=%d bytes=%d ns=%d alloc=%d scores=%d sha=%x",i+1,arm,rep,sourceBytes,m.size,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,len(g),h);m.file.Close();os.Remove(path)}
  full.file.Close();os.Remove(fullPath)
 }
}
