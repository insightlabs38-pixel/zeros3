package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLASWavePackets4264(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File,SHA string;Size int64}
 var m struct{Source,WDP,Internal fixture;Points,UniquePackets int;Descriptors []struct{Index,Bits,Compression int;Samples,Spacing uint32;RawSHA string};Rows []struct{Ordinal,Offset,Size uint64;Index uint8;PacketSHA string;SampleControls []struct{Index uint64;Raw string}};IncompleteControls []struct{File,SHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4263/out/result.json");must(e);must(json.Unmarshal(b,&m));if len(m.Rows)!=2535||len(m.Descriptors)!=100{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type src struct{path string;hash [32]byte;size int64}
 add:=func(dir,file,sha,path string)src{b,e:=os.ReadFile(filepath.Join(dir,file));must(e);h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=sha{t.Fatal("source")};op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));return src{path,h,int64(len(b))}}
 las:=add(os.Getenv("ZS4263_INPUT"),m.Source.File,m.Source.SHA,"/cloud.las");wdp:=add(os.Getenv("ZS4263_INPUT"),m.WDP.File,m.WDP.SHA,"/cloud.wdp");internal:=add(os.Getenv("ZS4263_DERIVED"),m.Internal.File,m.Internal.SHA,"/internal.las")
 var incomplete []src;for i,x:=range m.IncompleteControls{incomplete=append(incomplete,add(filepath.Join(os.Getenv("ZS4215_INPUT"),"laspy"),x.File,x.SHA,fmt.Sprintf("/incomplete-%d",i)))}
 root,e:=w.Commit();must(e);must(w.Close())
 l:=LASWaveformLimits{LAS:LASPhysicalLimits{SourceBytes:32<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096},WaveBytes:4<<20,PacketBytes:4096,Descriptors:255}
 total,samples:=0,0
 for _,x:=range []struct{las,wdp src}{{las,wdp},{internal,src{}}}{
  v,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,x.las.path,x.wdp.path,root.Commitment(),x.las.hash,x.wdp.hash,x.las.size,x.wdp.size,l);must(e)
  for _,q:=range m.Descriptors{d,e:=v.Descriptor(uint8(q.Index));must(e);if !d.Present||int(d.Bits)!=q.Bits||int(d.Compression)!=q.Compression||d.Samples!=q.Samples||d.Spacing!=q.Spacing||fmt.Sprintf("%x",sha256.Sum256(d.Raw[:]))!=q.RawSHA{t.Fatal("descriptor")}}
  seen:=map[[3]uint64]bool{}
  for _,q:=range m.Rows{p,e:=v.Packet(ctx,q.Ordinal);must(e);if !p.Present||p.Offset!=q.Offset||p.Size!=q.Size||p.Descriptor.Index!=q.Index{t.Fatal("packet descriptor")};seen[[3]uint64{uint64(p.Descriptor.Index),p.Offset,p.Size}]=true
   _,b,e:=v.ReadSamples(ctx,q.Ordinal,0,uint64(p.Descriptor.Samples));must(e);if uint64(len(b))!=q.Size||fmt.Sprintf("%x",sha256.Sum256(b))!=q.PacketSHA{t.Fatal("exact waveform packet")};total++
   for _,r:=range q.SampleControls{_,b,e:=v.ReadSamples(ctx,q.Ordinal,r.Index,1);must(e);if fmt.Sprintf("%x",b)!=r.Raw{t.Fatal("sample bytes")};samples++}
  }
  if len(seen)!=m.UniquePackets{t.Fatal("packet alias geometry")}
  if _,_,e:=v.ReadSamples(ctx,0,0,1<<20);e==nil{t.Fatal("sample bound")};if _,e:=v.Packet(ctx,uint64(m.Points));e==nil{t.Fatal("ordinal")};must(v.Close());if _,e:=v.Packet(ctx,0);e==nil{t.Fatal("closed")}
 }
 for _,x:=range incomplete{if v,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,x.path,"",root.Commitment(),x.hash,[32]byte{},x.size,0,l);e==nil||v!=nil{t.Fatal("incomplete actual source")}}
 wrong:=wdp.hash;wrong[0]^=1;if v,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,las.path,wdp.path,root.Commitment(),las.hash,wrong,las.size,wdp.size,l);e==nil||v!=nil{t.Fatal("companion identity")}
 bad:=l;bad.WaveBytes=wdp.size-1;if _,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,las.path,wdp.path,root.Commitment(),las.hash,wdp.hash,las.size,wdp.size,bad);e==nil{t.Fatal("wave bounds")}
 bad=l;bad.Descriptors=1;if _,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,las.path,wdp.path,root.Commitment(),las.hash,wdp.hash,las.size,wdp.size,bad);e==nil{t.Fatal("descriptor bounds")}
 t.Logf("actual LAS waveform external/internal exact packets=%d selected samples=%d",total,samples)
}
