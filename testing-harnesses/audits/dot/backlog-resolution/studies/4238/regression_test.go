package main
import("context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLAZChunkTable4238(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var files []struct{Source,SourceSHA string;Root,Compressor,ChunkCount int;Size,TableOffset int64;NominalChunk uint32;Rows []struct{Offset,Bytes int64;First,Points uint64;CompressedSHA string}}
 var controls []struct{Label,SHA,CanonicalSHA string;Adaptive bool;Count,Bytes int}
 read:=func(p string,v any){t.Helper();b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 read("/tmp/zs-resume/studies/4235/out/result.json",&files);read("/tmp/zs-resume/studies/4237/out/controlled.json",&controls)
 if len(files)!=18||len(controls)!=5{t.Fatal("inventory")}
 total:=0
 for _,x:=range controls{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4237_INPUT"),x.Label+".bin"));must(e);if len(b)!=x.Bytes||fmt.Sprintf("%x",sha256.Sum256(b))!=x.SHA{t.Fatal("producer table")}
  rows,e:=decodeLAZChunkTable(ctx,b,x.Adaptive,x.Count);must(e);if len(rows)!=x.Count{t.Fatal("count")}
  h:=sha256.New();var q [8]byte;for _,r:=range rows{binary.LittleEndian.PutUint32(q[:],r.Points);binary.LittleEndian.PutUint32(q[4:],r.Bytes);h.Write(q[:])};if fmt.Sprintf("%x",h.Sum(nil))!=x.CanonicalSHA{t.Fatal("arithmetic exactness",x.Label)}
  total+=len(rows)
  for _,short:=range []int{0,7,11,len(b)-1}{if short>=0&&short<len(b){if r,e:=decodeLAZChunkTable(ctx,b[:short],x.Adaptive,x.Count);e==nil||r!=nil{t.Fatal("truncation",x.Label,short)}}}
  if r,e:=decodeLAZChunkTable(ctx,b,x.Adaptive,x.Count-1);e==nil||r!=nil{t.Fatal("count limit")}
  if r,e:=decodeLAZChunkTable(ctx,append(append([]byte(nil),b...),0),x.Adaptive,x.Count);e==nil||r!=nil{t.Fatal("extra tail")}
 }
 if r,e:=decodeLAZChunkTable(ctx,make([]byte,8),false,0);e!=nil||len(r)!=0{t.Fatal("empty table",e)}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 roots:=[]string{os.Getenv("ZS4215_INPUT"),os.Getenv("ZS4216_INPUT"),os.Getenv("ZS4219_INPUT")}
 hashes:=make([][32]byte,len(files));paths:=make([]string,len(files))
 for i,f:=range files{raw,e:=os.ReadFile(filepath.Join(roots[f.Root],f.Source));must(e);hashes[i]=sha256.Sum256(raw);if fmt.Sprintf("%x",hashes[i])!=f.SourceSHA||int64(len(raw))!=f.Size{t.Fatal("source")};paths[i]=fmt.Sprintf("/source-%d",i);op:=FileTreeOp{Op:"put",Path:paths[i],Data:raw};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close())
 phys:=LASPhysicalLimits{SourceBytes:128<<20,PointRecords:1<<25,PointBytes:65535,VLRs:4096,EVLRs:4096}
 limits:=LAZChunkTableLimits{Chunks:8192,TableBytes:8<<20}
 var bytes int64;chunks:=0
 for i,f:=range files{v,e:=s.FileTreeOpenLASPhysical(ctx,root.Tree,root.Gen,paths[i],root.Commitment(),hashes[i],f.Size,phys);must(e);rows,e:=v.LAZChunkTable(ctx,limits);must(e);if len(rows)!=f.ChunkCount{t.Fatal(f.Source,"count")}
  for j,c:=range rows{x:=f.Rows[j];if c.Offset!=x.Offset||c.Size!=x.Bytes||c.First!=x.First||c.Points!=x.Points{t.Fatal("chunk span",f.Source,j)};b:=make([]byte,c.Size);n,e:=v.ReadAt(b,c.Offset);must(e);if n!=len(b)||fmt.Sprintf("%x",sha256.Sum256(b))!=x.CompressedSHA{t.Fatal("wire")};bytes+=c.Size;chunks++}
  if r,e:=v.LAZChunkTable(ctx,LAZChunkTableLimits{Chunks:0,TableBytes:8<<20});e==nil||r!=nil{t.Fatal("chunk cap")}
  if r,e:=v.LAZChunkTable(ctx,LAZChunkTableLimits{Chunks:8192,TableBytes:8});e==nil||r!=nil{t.Fatal("byte cap")}
  cx,stop:=context.WithCancel(ctx);stop();if r,e:=v.LAZChunkTable(cx,limits);e==nil||r!=nil{t.Fatal("cancel")}
  must(v.Close());if _,e:=v.LAZChunkTable(ctx,limits);e==nil{t.Fatal("closed")}
 }
 t.Logf("LAZ actual chunks=%d wire bytes=%d controlled integer rows=%d",chunks,bytes,total)
}
