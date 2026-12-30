package main
import("context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLAZLayerEOF4262(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var inputs []struct{Source,File,WireSHA string;Size,PointOffset,TableOffset int64;Chunks,Compressor int;ExternalExact bool}
 var original []struct{Source string;Rows []struct{Offset,Bytes int64;First,Points uint64;CompressedSHA string;Layers []struct{Name,SHA string;Offset,Bytes int64}}}
 load:=func(p string,v any){b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 load("/tmp/zs-resume/studies/4260/out/result.json",&inputs);load("/tmp/zs-resume/studies/4235/out/result.json",&original)
 if len(inputs)!=6{t.Fatal("inventory")};s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type source struct{path string;hash [32]byte;size int64};var src,bad []source
 add:=func(path string,b []byte)source{h:=sha256.Sum256(b);op:=FileTreeOp{Op:"put",Path:path,Data:b};must(w.Apply(&op));return source{path,h,int64(len(b))}}
 for i,x:=range inputs{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4260_INPUT"),x.File));must(e);if !x.ExternalExact||int64(len(b))!=x.Size||fmt.Sprintf("%x",sha256.Sum256(b))!=x.WireSHA{t.Fatal("source")};src=append(src,add(fmt.Sprintf("/valid-%d",i),b))
  if i==2{for j:=0;j<3;j++{q:=append([]byte(nil),b...);switch j{case 0:q=q[:len(q)-8];case 1:binary.LittleEndian.PutUint64(q[len(q)-8:],uint64(len(q)));case 2:binary.LittleEndian.PutUint64(q[x.PointOffset:],^uint64(1))};bad=append(bad,add(fmt.Sprintf("/bad-%d",j),q))}}
 }
 root,e:=w.Commit();must(e);must(w.Close());phys:=LASPhysicalLimits{SourceBytes:64<<20,PointRecords:1<<24,PointBytes:65535,VLRs:4096,EVLRs:4096};l:=LAZLayerLimits{Chunks:8192,LayersPerChunk:1024,TotalLayers:1<<20}
 open:=func(q source)*LASPhysicalView{v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),q.hash,q.size,phys);must(e);return v}
 chunks,layers:=0,0
 for i,x:=range inputs{v:=open(src[i]);q,e:=v.LayeredLAZLayout(ctx,l)
  if x.Compressor!=3{if e==nil{t.Fatal("legacy alternate unsupported")};must(v.Close());continue};must(e)
  if len(q.Chunks)!=x.Chunks||q.TableOffset!=x.TableOffset{t.Fatal("EOF chunk count or pointer")}
  found:=false;for _,o:=range original{if o.Source!=x.Source{continue};found=true;for j,c:=range q.Chunks{p:=o.Rows[j];if c.Offset!=p.Offset||c.Size!=p.Bytes||c.First!=p.First||c.Points!=p.Points||len(c.Layers)!=len(p.Layers){t.Fatal("original layer extents")};b:=make([]byte,c.Size);n,e:=v.ReadAt(b,c.Offset);must(e);if n!=len(b)||fmt.Sprintf("%x",sha256.Sum256(b))!=p.CompressedSHA{t.Fatal("original chunk")}
   for k,a:=range c.Layers{v:=p.Layers[k];if a.Name!=v.Name||a.Offset!=v.Offset||a.Size!=v.Bytes||fmt.Sprintf("%x",sha256.Sum256(b[a.Offset-c.Offset:a.Offset-c.Offset+a.Size]))!=v.SHA{t.Fatal("exact original layer")};layers++};chunks++}}
  if !found{t.Fatal("source reference")};must(v.Close())
 }
 for _,x:=range bad{v:=open(x);if q,e:=v.LayeredLAZLayout(ctx,l);e==nil||len(q.Chunks)!=0{t.Fatal("invalid EOF geometry")};must(v.Close())}
 t.Logf("actual alternate EOF layered controls=%d chunks=%d layer spans=%d",len(inputs),chunks,layers)
}
