package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestBacklogNativeHDF5Dense4479(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var a [32]byte;copy(a[:],b);return a}
 var panel struct{Rows []struct{File,FileSHA string;Targets []struct{Name,WireSHA string;Offset,WireBytes int64};Aliases []struct{Name string;Target int}}}
 var ref struct{Rows []struct{File,FileSHA string;Targets []int64;Links int}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4477/out/result.json");must(e);must(json.Unmarshal(b,&panel));b,e=os.ReadFile("/tmp/zs-resume/studies/4478/out/result.json");must(e);must(json.Unmarshal(b,&ref))
 var paths,meta,full int64
 for i,q:=range panel.Rows{v:=ref.Rows[i];if v.File!=q.File||v.Links!=len(q.Aliases)+len(q.Targets){t.Fatal("reference")};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4477_INPUT"),q.File));must(e);wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};root:=int64(binary.LittleEndian.Uint64(b[36:]));r:=bytes.NewReader(b)
  for j,a:=range q.Targets{d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"observations/"+a.Name,int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);if d.Physical.ObjectHeader!=v.Targets[j]||len(d.Physical.Chunks)==0||d.Physical.Chunks[0].Offset!=a.Offset||d.Physical.Chunks[0].SHA!=id(a.WireSHA){t.Fatal("target physical")};paths++;meta+=d.Physical.MetadataBytes;full+=int64(len(b))}
  for j,a:=range q.Aliases{h:=hdf5LegacyReader{ctx:ctx,r:r,size:int64(len(b)),budget:1<<20,maxNodes:1000};got,e:=h.modernResolvePath(root,"observations/"+a.Name);must(e);if got!=v.Targets[a.Target]{t.Fatal("alias",q.File,a.Name,got,v.Targets[a.Target])};paths++;meta+=h.read;full+=int64(len(b))
   if j%127==0{d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"observations/"+a.Name,int64(len(b)),1<<20,1<<20,100000,1000,20000);must(e);target:=q.Targets[a.Target];if d.Physical.ObjectHeader!=got||d.Physical.Chunks[0].Offset!=target.Offset{t.Fatal("alias physical")};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,[]uint64{0,0},target.WireBytes);must(e);if sha256.Sum256(z)!=id(target.WireSHA){t.Fatal("physical proof")}}
  }
  h:=hdf5LegacyReader{ctx:ctx,r:r,size:int64(len(b)),budget:1<<20,maxNodes:1000};if _,e:=h.modernResolvePath(root,"observations/not-present");e==nil{t.Fatal("absent link")}
 }
 if paths!=4616{t.Fatal("inventory",paths)};t.Logf("exact actual dense links=%d selected metadata bytes=%d full-file bytes each lookup baseline=%d",paths,meta,full)
}
func TestBacklogNativeHDF5DenseCollision4479(t *testing.T){
 ctx:=context.Background();var panel struct{Rows []struct{File,FileSHA string;Collision struct{Names []string;Hash uint32};CollisionTargets []int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4481/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&panel);e!=nil{t.Fatal(e)};if len(panel.Rows)!=1{t.Fatal("fixture")};q:=panel.Rows[0];b,e=os.ReadFile(filepath.Join(os.Getenv("ZS4480_INPUT"),q.File));if e!=nil{t.Fatal(e)};wh:=sha256.Sum256(b);if hex.EncodeToString(wh[:])!=q.FileSHA||len(q.Collision.Names)!=2||q.CollisionTargets[0]==q.CollisionTargets[1]{t.Fatal("fixture identity")}
 for i,name:=range q.Collision.Names{if hdf5ModernChecksum([]byte(name))!=q.Collision.Hash{t.Fatal("shared name hash")};d,e:=BuildHDF5ModernPhysicalDirectory(ctx,bytes.NewReader(b),int64(len(b)),wh,"observations/"+name,int64(len(b)),1<<20,1<<20,100000,1000,20000);if e!=nil||d.Physical.ObjectHeader!=q.CollisionTargets[i]{t.Fatal("distinct colliding hard link",i,e)}}
 t.Log("actual HDF5 name-index equal-hash pair independently resolves distinct target objects")
}
