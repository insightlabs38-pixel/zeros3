package main
import("context";"crypto/sha256";"encoding/json";"encoding/binary";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLASWaveBatch4266(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type fixture struct{File,SHA string;Size int64}
 var m struct{Source,WDP,Internal fixture;Rows []struct{Ordinal,Offset,Size uint64;Index uint8;PacketSHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4263/out/result.json");must(e);must(json.Unmarshal(b,&m))
 var r struct{Panels []struct{Name,ResultSHA string;Ordinals []uint64;ScalarBytes int64;Arms []struct{Gap,Calls int;BodyBytes int64}}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4266/out/reference.json");must(e);must(json.Unmarshal(b,&r))
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type src struct{path string;hash [32]byte;size int64}
 put:=func(dir string,f fixture,path string)src{b,e:=os.ReadFile(filepath.Join(dir,f.File));must(e);h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=f.SHA{t.Fatal("source")};op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));return src{path,h,int64(len(b))}}
 las:=put(os.Getenv("ZS4263_INPUT"),m.Source,"/cloud.las");wdp:=put(os.Getenv("ZS4263_INPUT"),m.WDP,"/cloud.wdp");internal:=put(os.Getenv("ZS4263_DERIVED"),m.Internal,"/internal.las")
 // Source-derived control changes only selected descriptor/offset fields.
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4263_INPUT"),m.Source.File));must(e)
 pointStart:=int(binary.LittleEndian.Uint32(raw[96:100]));pointWidth:=int(binary.LittleEndian.Uint16(raw[105:107]))
 if pointWidth<59{t.Fatal("point width")}
 raw[pointStart+30]=0
 binary.LittleEndian.PutUint64(raw[pointStart+pointWidth+31:],^uint64(0))
 control:=src{"/control.las",sha256.Sum256(raw),int64(len(raw))}
 op:=FileTreeOp{Op:"put",Path:control.path,Data:raw};must(w.Apply(&op))
 root,e:=w.Commit();must(e);must(w.Close())
 open:=LASWaveformLimits{LAS:LASPhysicalLimits{SourceBytes:32<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096},WaveBytes:4<<20,PacketBytes:4096,Descriptors:255}
 lim:=LASWaveBatchLimits{Records:3000,OutputBytes:1<<20,ReadBytes:1<<20,MaxSpanBytes:16384}
 for _,x:=range []struct{las,wdp src}{{las,wdp},{internal,src{}}}{
  v,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,x.las.path,x.wdp.path,root.Commitment(),x.las.hash,x.wdp.hash,x.las.size,x.wdp.size,open);must(e)
  for _,p:=range r.Panels{
   a:=p.Arms[0];if a.Gap!=0{t.Fatal("expected gap-free")}
   got,st,e:=v.ReadPackets(ctx,p.Ordinals,lim);must(e);if len(got)!=len(p.Ordinals)||st.PacketReads!=a.Calls||st.ReadBytes!=a.BodyBytes||st.OutputBytes!=p.ScalarBytes{t.Fatalf("%s geometry %+v",p.Name,st)}
   seen:=map[uint64]bool{};h:=sha256.New()
   for i,o:=range p.Ordinals{q:=m.Rows[o];g:=got[i];seen[o]=true;if g.Packet.Ordinal!=o||g.Packet.Offset!=q.Offset||g.Packet.Size!=q.Size||g.Packet.Descriptor.Index!=q.Index||fmt.Sprintf("%x",sha256.Sum256(g.Raw))!=q.PacketSHA{t.Fatal("exact packet")};h.Write(g.Raw)}
   if st.PointRows!=len(seen)||fmt.Sprintf("%x",h.Sum(nil))!=p.ResultSHA{t.Fatal("caller order or unique point rows")}
   exact:=lim;exact.Records=len(p.Ordinals);exact.OutputBytes=st.OutputBytes;exact.ReadBytes=st.ReadBytes
   if _,_,e:=v.ReadPackets(ctx,p.Ordinals,exact);e!=nil{t.Fatal("exact cap",e)}
   for _,under:=range []LASWaveBatchLimits{{exact.Records-1,exact.OutputBytes,exact.ReadBytes,exact.MaxSpanBytes},{exact.Records,exact.OutputBytes-1,exact.ReadBytes,exact.MaxSpanBytes},{exact.Records,exact.OutputBytes,exact.ReadBytes-1,exact.MaxSpanBytes}}{if z,s,e:=v.ReadPackets(ctx,p.Ordinals,under);e==nil||z!=nil||s!=(LASWaveBatchStats{}){t.Fatal("under cap",p.Name)}}
   t.Logf("actual %s rows=%d packetReads=%d->%d logical=%d->%d",p.Name,st.PointRows,len(p.Ordinals),st.PacketReads,p.ScalarBytes,st.ReadBytes)
  }
  z,_,e:=v.ReadPackets(ctx,[]uint64{0,0,0},lim);must(e);old:=z[1].Raw[0];z[0].Raw[0]^=255;if z[1].Raw[0]!=old||z[2].Raw[0]!=old{t.Fatal("duplicate alias")}
  if a,st,e:=v.ReadPackets(ctx,nil,lim);e!=nil||len(a)!=0||st!=(LASWaveBatchStats{}){t.Fatal("empty")}
  cancel,stop:=context.WithCancel(ctx);stop();if a,st,e:=v.ReadPackets(cancel,[]uint64{0},lim);e==nil||a!=nil||st!=(LASWaveBatchStats{}){t.Fatal("canceled")}
  if a,st,e:=v.ReadPackets(ctx,[]uint64{0,uint64(len(m.Rows))},lim);e==nil||a!=nil||st!=(LASWaveBatchStats{}){t.Fatal("bad ordinal")}
  tiny:=lim;tiny.MaxSpanBytes=1;if a,st,e:=v.ReadPackets(ctx,[]uint64{0},tiny);e==nil||a!=nil||st!=(LASWaveBatchStats{}){t.Fatal("span bound")}
  must(v.Close());if a,st,e:=v.ReadPackets(ctx,nil,lim);e==nil||a!=nil||st!=(LASWaveBatchStats{}){t.Fatal("closed")}
 }
 v,e:=s.FileTreeOpenLASWaveform(ctx,root.Tree,root.Gen,control.path,wdp.path,root.Commitment(),control.hash,wdp.hash,control.size,wdp.size,open);must(e);defer v.Close()
 z,st,e:=v.ReadPackets(ctx,[]uint64{0,2,0},lim);must(e)
 if len(z)!=3||z[0].Packet.Present||z[2].Packet.Present||len(z[0].Raw)!=0||len(z[2].Raw)!=0||!z[1].Packet.Present||st.PointRows!=2||st.PacketReads!=1{t.Fatal("absent waveform control")}
 if z,st,e:=v.ReadPackets(ctx,[]uint64{0,2,1},lim);e==nil||z!=nil||st!=(LASWaveBatchStats{}){t.Fatal("invalid packet offset control")}
}
