package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"os";"testing")
func TestNativeBtrfsSendLinearReplay4657(t *testing.T){
 type row struct{Path,Kind,SHA,TargetSHA string;Ino uint64;Mode,UID,GID,Links uint32;Rdev uint64;Size,AllocatedLogical,TargetBytes int64;Mtime []int64;Xattrs []struct{Name,SHA string;Bytes int};Selected []struct{Offset,Bytes int64;SHA string}}
 var m struct{SourceSHA string;Roots []struct{Root []json.RawMessage;Rows []row}}
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4656/out/result.json");must(e);must(json.Unmarshal(raw,&m));id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);must(e);if len(z)!=32{t.Fatal("digest")};return [32]byte(z)};identity:=func(a []json.RawMessage)BtrfsSendReplayIdentity{var u string;var n uint64;if len(a)!=2{t.Fatal("root identity")};must(json.Unmarshal(a[0],&u));must(json.Unmarshal(a[1],&n));z,e:=hex.DecodeString(u);must(e);return BtrfsSendReplayIdentity{[16]byte(z),n}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);must(w.Apply(&FileTreeOp{Op:"put",Path:"/demo.sendstream",File:"/tmp/zs-resume/studies/4655/fixtures/demo.sendstream"}));must(w.Apply(&FileTreeOp{Op:"put",Path:"/missing-parent.stream",File:os.Getenv("ZS4650_STREAM")}));source,e:=w.Commit();must(e);must(w.Close());s.sealSegments();src:=ComposeSource{Tree:source.Tree,Generation:source.Gen,Commitment:fmt.Sprintf("%x",source.Commitment()),Path:"/demo.sendstream"}
 ctx:=context.Background();roots,e:=s.FileTreeImportBtrfsSendV1(ctx,src,id(m.SourceSHA),8<<20,1<<20,1<<20,128<<30,8<<20,64<<10,10,1000,10000);must(e);if len(roots)!=2||roots[0].Root.Tree!=roots[1].Root.Tree||roots[1].Root.Gen!=roots[0].Root.Gen+1{t.Fatal("native linear generations")}
 var paths,regular,aliases,huge,special int
 for i,q:=range m.Roots{a:=roots[i];if a.Identity!=identity(q.Root){t.Fatal("source identity")};rd,e:=s.FileTreeOpenReader(a.Root.Tree,a.Root.Gen);must(e);seen:=map[uint64]uint64{};count:=0;must(rd.Walk("/",func(v FileTreeInfo)error{count++;return nil}));if count!=len(q.Rows){t.Fatal("native inventory",count,len(q.Rows))}
 for _,r:=range q.Rows{v,e:=rd.Stat(r.Path);must(e);if v.Mode!=r.Mode&0xfff||v.UID!=r.UID||v.GID!=r.GID||v.Mtime.Unix()!=r.Mtime[0]||int64(v.Mtime.Nanosecond())!=r.Mtime[1]{t.Fatal("native metadata",i,r.Path,v.Mtime,r.Mtime)};kind:=ftTypes[ftTypeOf(v.Type)].name
 switch r.Kind{case "dir":if !v.IsDir(){t.Fatal("directory")}
 case "file":if kind!="file"||v.Size!=r.Size{t.Fatal("file type/size")};f,e:=rd.Open(r.Path);must(e);if r.SHA!=""{h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,v.Size));must(e);if n!=r.Size||fmt.Sprintf("%x",h.Sum(nil))!=r.SHA{t.Fatal("file hash",i,r.Path)}}else{var allocated int64;must(f.Extents(func(x FileTreeExtent)error{allocated+=x.Len;return nil}));if allocated!=r.AllocatedLogical||allocated!=0{t.Fatal("huge file allocated data")};for _,q:=range r.Selected{b:=make([]byte,q.Bytes);n,e:=f.ReadAt(b,q.Offset);if e!=nil||n!=len(b)||sha256.Sum256(b)!=id(q.SHA){t.Fatal("selected huge sparse bytes")}};huge++};regular++
 case "symlink":if kind!="symlink"||int64(len(v.Target))!=r.TargetBytes||sha256.Sum256([]byte(v.Target))!=id(r.TargetSHA){t.Fatal("literal symlink")}
 case "fifo","socket","special":want:=r.Kind;if want=="special"{want="character device"};if kind!=want||v.Device!=r.Rdev{t.Fatal("native typed special metadata",r.Path,kind)};special++
 default:t.Fatal("source type")}
 if r.Kind!="dir"&&v.Nlink!=r.Links{t.Fatal("link count",r.Path,v.Nlink,r.Links)};if old:=seen[r.Ino];old!=0{if old!=v.Ino{t.Fatal("hardlink identity")};aliases++}else{seen[r.Ino]=v.Ino}
 x,e:=rd.Xattrs(r.Path);must(e);if len(x)!=len(r.Xattrs){t.Fatal("xattr count",r.Path)};for _,want:=range r.Xattrs{ok:=false;for _,v:=range x{if v.Name==want.Name{ok=true;if len(v.Value)!=want.Bytes||sha256.Sum256(v.Value)!=id(want.SHA){t.Fatal("raw xattr")}}};if !ok{t.Fatal("missing xattr")}};paths++
 };must(rd.Close())}
 if paths!=24||aliases!=2||huge!=2||special!=6{t.Fatal("native aggregate",paths,aliases,huge,special)}
 src.Path="/missing-parent.stream";if p,e:=s.FileTreeImportBtrfsSendV1(ctx,src,id("287e316e554a0199c22aaf11d5951e4b1a367519b50c447f4a9e7f30c3e07129"),8<<20,1<<20,1<<20,128<<30,8<<20,64<<10,10,1000,10000);e==nil||len(p)!=0{t.Fatal("missing original parent should not publish")}
 vr,e:=s.Verify(true);must(e);t.Logf("original full+incremental native typed paths=%d regular=%d aliases=%d huge zero files=%d special metadata=%d deep=%+v",paths,regular,aliases,huge,special,vr)
}
