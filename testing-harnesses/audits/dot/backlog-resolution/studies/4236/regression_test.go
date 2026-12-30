package main
import("context";"crypto/sha256";"encoding/json";"encoding/binary";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLAZLayerLayout4236(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var files []struct{Source,SourceSHA string;Root,Format,Compressor,ChunkCount int;Size,TableOffset int64;NominalChunk uint32;Rows []struct{Offset,Bytes int64;First,Points uint64;CompressedSHA,SeedSHA string;Layers []struct{Name,SHA string;Offset,Bytes int64}};Width int}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4235/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=18{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 roots:=[]string{os.Getenv("ZS4215_INPUT"),os.Getenv("ZS4216_INPUT"),os.Getenv("ZS4219_INPUT")}
 hashes:=make([][32]byte,len(files));paths:=make([]string,len(files))
 for i,f:=range files{raw,e:=os.ReadFile(filepath.Join(roots[f.Root],f.Source));must(e);hashes[i]=sha256.Sum256(raw);if fmt.Sprintf("%x",hashes[i])!=f.SourceSHA||int64(len(raw))!=f.Size{t.Fatal("source",f.Source)};paths[i]=fmt.Sprintf("/source-%d",i);op:=FileTreeOp{Op:"put",Path:paths[i],Data:raw};must(w.Apply(&op))}
 // Actual layered source with inconsistent typed geometry remains opaque.
 f:=files[0];raw,e:=os.ReadFile(filepath.Join(roots[f.Root],f.Source));must(e);var controls []struct{Path string;Hash [32]byte;Size int64}
 for i:=0;i<4;i++{
  b:=append([]byte(nil),raw...)
  switch i{case 0:binary.LittleEndian.PutUint32(b[f.Rows[0].Offset+int64(f.Width):],0);case 1:binary.LittleEndian.PutUint32(b[f.Rows[0].Offset+int64(f.Width)+4:],^uint32(0));case 2:binary.LittleEndian.PutUint64(b[int(binary.LittleEndian.Uint32(b[96:])):],^uint64(0));case 3:binary.LittleEndian.PutUint32(b[f.TableOffset:],1)}
  h:=sha256.Sum256(b);path:=fmt.Sprintf("/layer-control-%d",i);op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));controls=append(controls,struct{Path string;Hash [32]byte;Size int64}{path,h,int64(len(b))})
 }
 root,e:=w.Commit();must(e);must(w.Close())
 phys:=LASPhysicalLimits{SourceBytes:128<<20,PointRecords:1<<25,PointBytes:65535,VLRs:4096,EVLRs:4096}
 limits:=LAZLayerLimits{Chunks:8192,LayersPerChunk:1024,TotalLayers:1<<20}
 for _,c:=range controls{v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,c.Path,root.Commitment(),c.Hash,c.Size,phys);must(e);if q,e:=v.LayeredLAZLayout(ctx,limits);e==nil||len(q.Chunks)!=0{t.Fatal("invalid typed geometry")};var src [4]byte;if n,e:=v.ReadAt(src[:],0);e!=nil||n!=4||string(src[:])!="LASF"{t.Fatal("opaque source changed")};must(v.Close())}
 chunks,layers:=0,0;var bytes int64
 for i,f:=range files{
  v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,paths[i],root.Commitment(),hashes[i],f.Size,phys);must(e)
  q,e:=v.LayeredLAZLayout(ctx,limits)
  if f.Compressor!=3{if e==nil{t.Fatal("legacy claimed")};must(v.Close());continue}
  must(e);if q.TableOffset!=f.TableOffset||q.NominalPoints!=f.NominalChunk||len(q.Chunks)!=f.ChunkCount{t.Fatal("geometry",f.Source)}
  for j,c:=range q.Chunks{x:=f.Rows[j];if c.Offset!=x.Offset||c.Size!=x.Bytes||c.First!=x.First||c.Points!=x.Points||len(c.Layers)!=len(x.Layers){t.Fatal("chunk",f.Source,j)};chunks++
   b:=make([]byte,c.Size);n,e:=v.ReadAt(b,c.Offset);must(e);if n!=len(b)||fmt.Sprintf("%x",sha256.Sum256(b))!=x.CompressedSHA||fmt.Sprintf("%x",sha256.Sum256(b[:f.Width]))!=x.SeedSHA{t.Fatal("chunk wire")}
   for k,l:=range c.Layers{y:=x.Layers[k];if l.Name!=y.Name||l.Offset!=y.Offset||l.Size!=y.Bytes||fmt.Sprintf("%x",sha256.Sum256(b[l.Offset-c.Offset:l.Offset-c.Offset+l.Size]))!=y.SHA{t.Fatal("layer wire",f.Source,j,k)};layers++}
   bytes+=c.Size
  }
  for _,bad:=range []LAZLayerLimits{{Chunks:0,LayersPerChunk:1024,TotalLayers:1<<20},{Chunks:8192,LayersPerChunk:8,TotalLayers:1<<20},{Chunks:8192,LayersPerChunk:1024,TotalLayers:0}}{if x,e:=v.LayeredLAZLayout(ctx,bad);e==nil||len(x.Chunks)!=0{t.Fatal("cap")}}
  cx,cancel:=context.WithCancel(ctx);cancel();if _,e:=v.LayeredLAZLayout(cx,limits);e==nil{t.Fatal("cancel")}
  must(v.Close());if _,e:=v.LayeredLAZLayout(ctx,limits);e==nil{t.Fatal("close")}
 }
 t.Logf("native layered opaque extents chunks=%d layers=%d bytes=%d",chunks,layers,bytes)
}
