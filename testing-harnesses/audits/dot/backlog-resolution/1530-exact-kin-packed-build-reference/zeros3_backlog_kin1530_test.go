package main
import("bufio";"crypto/sha256";"encoding/binary";"io";"maps";"math/bits";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"testing";"time")
func buildPackedInv1530(t *testing.T,path string,rs []kinSketch)*inv1527{
 ordBits:=uint(max(1,bits.Len(uint(len(rs)-1))));if ordBits+shift1527>64{t.Fatal("packed geometry bound")}
 mask:=uint64(1)<<ordBits-1
 cnt:=make([]uint64,buckets1527+1)
 for _,k:=range rs{for _,f:=range k.fps{cnt[(f>>shift1527)+1]++}}
 for i:=1;i<len(cnt);i++{cnt[i]+=cnt[i-1]}
 next:=slices.Clone(cnt[:buckets1527]);packed:=make([]uint64,cnt[buckets1527])
 for i,k:=range rs{for _,f:=range k.fps{p:=f>>shift1527;packed[next[p]]=(f&((1<<shift1527)-1))<<ordBits|uint64(i);next[p]++}}
 file,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 off:=make([]uint64,buckets1527+1)
 headBytes:=len(off)*8
 if _,e=file.Write(make([]byte,headBytes));e!=nil{t.Fatal(e)}
 // Native metadata fields byte-identical to original reference; buffer
 // writes to avoid 120k tiny writes.
 bw:=bufio.NewWriterSize(file,1<<20)
 for _,r:=range rs{if _,e=bw.Write(r.sha[:]);e!=nil{t.Fatal(e)};if e=bw.WriteByte(r.lvl);e!=nil{t.Fatal(e)}}
 var bodyBytes uint64
 var scratch [30]byte
 for p:=0;p<buckets1527;p++{
  off[p]=bodyBytes
  row:=packed[cnt[p]:cnt[p+1]];slices.Sort(row);last:=uint64(p)<<shift1527
  for i:=0;i<len(row);{
   key:=row[i]>>ordBits;f:=uint64(p)<<shift1527|key;j:=i+1;for j<len(row)&&row[j]>>ordBits==key{j++}
   b:=binary.AppendUvarint(scratch[:0],f-last);b=binary.AppendUvarint(b,uint64(j-i));if _,e=bw.Write(b);e!=nil{t.Fatal(e)};bodyBytes+=uint64(len(b));last=f
   var prev uint64;for _,r:=range row[i:j]{id:=r&mask;b=binary.AppendUvarint(scratch[:0],id-prev);if _,e=bw.Write(b);e!=nil{t.Fatal(e)};bodyBytes+=uint64(len(b));prev=id};i=j
  }
 }
 off[buckets1527]=bodyBytes;if e=bw.Flush();e!=nil{t.Fatal(e)}
 if _,e=file.Seek(0,io.SeekStart);e!=nil{t.Fatal(e)}
 var head []byte;for _,x:=range off{head=binary.LittleEndian.AppendUint64(head,x)}
 if _,e=file.Write(head);e!=nil{t.Fatal(e)};if e=file.Close();e!=nil{t.Fatal(e)}
 f,e:=os.Open(path);if e!=nil{t.Fatal(e)}
 meta:=int64(headBytes+33*len(rs));return &inv1527{off,f,meta+int64(bodyBytes),meta}
}
func fileSHA1530(t *testing.T,p string)[32]byte{f,e:=os.Open(p);if e!=nil{t.Fatal(e)};defer f.Close();h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{t.Fatal(e)};var x [32]byte;copy(x[:],h.Sum(nil));return x}
func TestBacklogKinPackedBuild1530(t *testing.T){
 for _,co:=range []struct{name string;cluster bool}{{"uniform",false},{"clustered",true}}{
  t.Run(co.name,func(t *testing.T){
   const n=120000;rs:=make([]kinSketch,n);rnd:=rand.New(rand.NewPCG(1527,195));clusters:=make([][]uint64,n/16+1)
   if co.cluster{for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}}
   for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};if co.cluster{k.fps=append(k.fps,clusters[i/16]...)};for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
   at:=make([]kinSketch,8);for i:=range at{k:=rs[(i*7919)%len(rs)];k.fps=slices.Clone(k.fps);for j:=0;j<len(k.fps)/4;j++{k.fps[j]^=1<<25};at[i]=k}
   dir:=t.TempDir();old,new:=filepath.Join(dir,"old"),filepath.Join(dir,"new");var want [32]byte;var scores map[[2]int32]int64
   for rep:=0;rep<3;rep++{arms:=[]string{"stock","packed"};if rep&1!=0{slices.Reverse(arms)}
    for _,arm:=range arms{
     path:=old;if arm=="packed"{path=new}
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);st:=time.Now()
     var iv *inv1527;if arm=="stock"{iv=buildInv1527(t,path,rs)}else{iv=buildPackedInv1530(t,path,rs)}
     dt:=time.Since(st);runtime.ReadMemStats(&b);sha:=fileSHA1530(t,path);got,_,_:=scoreInv1527(t,iv,at,rs);iv.file.Close()
     if scores==nil{want=sha;scores=got}else if want!=sha||!maps.Equal(scores,got){t.Fatal("byte-identical persisted posting index or exact coverage")}
     t.Logf("kin1530 cohort=%s arm=%s rep=%d bytes=%d ns=%d alloc=%d sha=%x scores=%d",co.name,arm,rep,iv.size,dt.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,sha,len(got))
    }
   }
  })
 }
}
