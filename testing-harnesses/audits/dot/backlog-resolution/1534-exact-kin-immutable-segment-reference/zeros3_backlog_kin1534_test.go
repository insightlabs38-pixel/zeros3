package main
import("crypto/sha256";"encoding/binary";"fmt";"maps";"math/rand/v2";"os";"path/filepath";"runtime";"testing";"time")
type seg1534 struct{iv *dyn1532;rs []kinSketch;start int}
func querySegments1534(t *testing.T,segs []seg1534,at []kinSketch)(map[[2]int32]int64,int64,int){
 out:=map[[2]int32]int64{};var read int64;pages:=0
 for _,s:=range segs{m,b,p:=scoreDynamic1532(t,s.iv,at,s.rs);read+=b;pages+=int(p);for k,v:=range m{k[1]+=int32(s.start);if _,ok:=out[k];ok{t.Fatal("ordinal overlap")};out[k]=v}}
 return out,read,pages
}
func TestBacklogKinSegments1534(t *testing.T){
 const baseN=120000;const tailN=4096;const per=64
 rnd:=rand.New(rand.NewPCG(1527,195));rs:=make([]kinSketch,baseN+tailN);clusters:=make([][]uint64,baseN/16+1)
 for i:=range clusters{for k:=0;k<40;k++{clusters[i]=append(clusters[i],(rnd.Uint64()&((1<<42)-1))<<6|12)}}
 for i:=range rs{var id [8]byte;binary.LittleEndian.PutUint64(id[:],uint64(i));k:=kinSketch{sha:sha256.Sum256(id[:]),lvl:12};ci:=i/16;if i>=baseN{ci=(i*7919)%len(clusters)};k.fps=append(k.fps,clusters[ci]...);for len(k.fps)<64{k.fps=append(k.fps,(rnd.Uint64()&((1<<42)-1))<<6|12)};if i%4096==0{k.fps[63]=k.fps[0]};rs[i]=k}
 dir:=t.TempDir();st:=time.Now();base:=buildDynamicInv1532(t,filepath.Join(dir,"base"),rs[:baseN],16);baseTime:=time.Since(st);defer base.file.Close()
 t.Logf("kin1534 base records=%d bytes=%d build_ms=%d",baseN,base.size,baseTime.Milliseconds())
 segs:=[]seg1534{{base,rs[:baseN],0}};var updates int64;var build time.Duration
 for i:=0;i<64;i++{
  start:=baseN+i*per;end:=start+per
  st=time.Now();iv:=buildDynamicInv1532(t,filepath.Join(dir,fmt.Sprintf("tail-%02d",i)),rs[start:end],5);build+=time.Since(st);updates+=iv.size;segs=append(segs,seg1534{iv,rs[start:end],start});defer iv.file.Close()
  switch i+1{case 1,4,16,64:
   // Exactly the same complete 8 arrival sketches across arms, with half
   // based on newly appended relatives and half on immutable base relatives.
   at:=make([]kinSketch,8);for j:=range at{idx:=(j*7919)%baseN;if j>=4{idx=baseN+(j*11)%(end-baseN)};k:=rs[idx];k.fps=append([]uint64(nil),k.fps...);for m:=0;m<len(k.fps)/4;m++{k.fps[m]^=1<<25};at[j]=k}
   var payload []byte;for _,k:=range rs[:end]{payload=k.append(payload)};forward:=kinFrame([]byte(kinMagic),payload);size:=len(forward);fwd:=filepath.Join(dir,"forward");if e:=os.WriteFile(fwd,forward,0644);e!=nil{t.Fatal(e)};payload=nil;forward=nil
   want:=scoreForward1527(t,fwd,at);got,read,pages:=querySegments1534(t,segs,at);if !maps.Equal(want,got){t.Fatal("exact segment coverage",i+1,len(want),len(got))}
   t.Logf("kin1534 segments=%d records=%d forward=%d base=%d tail_bytes=%d update_build_ms=%d query_read=%d query_pages=%d exact_scores=%d",i+1,end,size,base.size,updates,build.Milliseconds(),read,pages,len(got))
   for rep:=0;rep<3;rep++{runtime.GC();st=time.Now();g,_,_:=querySegments1534(t,segs,at);dt:=time.Since(st);if !maps.Equal(want,g){t.Fatal("exact")};t.Logf("kin1534 segments=%d rep=%d query_ns=%d",i+1,rep,dt.Nanoseconds())}
   if i+1==64{st=time.Now();full:=buildDynamicInv1532(t,filepath.Join(dir,"full"),rs[:end],16);dt:=time.Since(st);g,rd,pg:=scoreDynamic1532(t,full,at,rs[:end]);if !maps.Equal(want,g){t.Fatal("exact full rebuilt coverage")};t.Logf("kin1534 rebuilt records=%d bytes=%d build_ms=%d read=%d pages=%d",end,full.size,dt.Milliseconds(),rd,pg);for rep:=0;rep<3;rep++{runtime.GC();st=time.Now();g,_,_=scoreDynamic1532(t,full,at,rs[:end]);dt:=time.Since(st);if !maps.Equal(want,g){t.Fatal("exact rebuilt")};t.Logf("kin1534 rebuilt rep=%d query_ns=%d",rep,dt.Nanoseconds())};full.file.Close()}
   os.Remove(fwd)
  }
 }
}
