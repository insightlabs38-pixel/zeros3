package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestNativeBtrfsImport4646(t *testing.T){
 type row struct{Path,SHA,RecordSHA string;Inode,Size uint64;Mode,UID,GID uint32;Xattrs []struct{Name,SHA string;Size int}}
 var m struct{Rows []struct{File,SourceSHA string;Rows []row}}
 var mt struct{Rows []struct{File,SourceSHA string;Rows []struct{Path,RecordSHA string;Inode uint64;MtimeSec int64;MtimeNsec int}}}
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4634/out/result.json");must(e);must(json.Unmarshal(raw,&m));raw,e=os.ReadFile("/tmp/zs-resume/studies/4647/out/result.json");must(e);must(json.Unmarshal(raw,&mt))
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);for i,q:=range m.Rows{must(w.Apply(&FileTreeOp{Op:"put",Path:fmt.Sprintf("/image-%d",i),File:filepath.Join(os.Getenv("ZS4630_INPUT"),q.File)}))};source,e:=w.Commit();must(e);must(w.Close());s.sealSegments()
 var paths,files,links,aliases,attrs int;var logical int64
 for i,q:=range m.Rows{if mt.Rows[i].File!=q.File||mt.Rows[i].SourceSHA!=q.SourceSHA||len(mt.Rows[i].Rows)!=len(q.Rows){t.Fatal("source timestamp identity")};src:=ComposeSource{Tree:source.Tree,Generation:source.Gen,Commitment:fmt.Sprintf("%x",source.Commitment()),Path:fmt.Sprintf("/image-%d",i)}
 root,e:=s.FileTreeImportBtrfs(ctx,src,id(q.SourceSHA),128<<20,16<<20,32<<20,1<<20,16<<20,1<<20,100,1000,10000,10,10000,1000,10,1<<20);must(e);rd,e:=s.FileTreeOpenReader(root.Tree,root.Gen);must(e);seen:=map[uint64]uint64{}
 for j,v:=range q.Rows{ts:=mt.Rows[i].Rows[j];if ts.Path!=v.Path||ts.Inode!=v.Inode||ts.RecordSHA!=v.RecordSHA{t.Fatal("mtime receipt identity")};info,e:=rd.Stat(v.Path);must(e);if info.Mode!=v.Mode&0xfff||info.UID!=v.UID||info.GID!=v.GID||info.Mtime.Unix()!=ts.MtimeSec||info.Mtime.Nanosecond()!=ts.MtimeNsec{t.Fatal("native source metadata",v.Path)};switch v.Mode&0xf000{case 0x4000:if !info.IsDir(){t.Fatal("directory")}
 case 0x8000:f,e:=rd.Open(v.Path);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,f.Info.Size));must(e);if uint64(n)!=v.Size||fmt.Sprintf("%x",h.Sum(nil))!=v.SHA{t.Fatal("native exact file",v.Path)};files++;logical+=n
 case 0xa000:if uint64(len(info.Target))!=v.Size||sha256.Sum256([]byte(info.Target))!=id(v.SHA){t.Fatal("literal symlink")};links++
 default:t.Fatal("unexpected inode")}
 if old:=seen[v.Inode];old!=0{if old!=info.Ino{t.Fatal("hardlink identity")};aliases++}else{seen[v.Inode]=info.Ino}
 xa,e:=rd.Xattrs(v.Path);must(e);if len(xa)!=len(v.Xattrs){t.Fatal("xattr count")};for _,a:=range v.Xattrs{ok:=false;for _,b:=range xa{if b.Name==a.Name{ok=true;if len(b.Value)!=a.Size||sha256.Sum256(b.Value)!=id(a.SHA){t.Fatal("xattr bytes")}}};if !ok{t.Fatal("missing xattr")};attrs++};paths++
 };must(rd.Close())
 if r,e:=s.FileTreeImportBtrfs(ctx,src,id(q.SourceSHA),128<<20,16<<20,1,1<<20,16<<20,1<<20,100,1000,10000,10,10000,1000,10,1<<20);e==nil||r!=nil{t.Fatal("logical budget publication")}
 }
 vr,e:=s.Verify(true);must(e);if paths!=98||files!=92||links!=2||aliases!=2||attrs!=2{t.Fatal("source inventory",paths,files,links,aliases,attrs)};t.Logf("actual native Btrfs import paths=%d files=%d logical=%d literal links=%d aliases=%d raw xattrs=%d deep=%+v",paths,files,logical,links,aliases,attrs,vr)
}
