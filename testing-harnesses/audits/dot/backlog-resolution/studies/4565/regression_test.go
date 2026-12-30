package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"testing";"path/filepath")
func TestAPFSHistorical4565(t *testing.T){
 type row struct{Path,SHA string;Inode,Parent uint64;Mode uint16;Size int64;Xattrs []struct{Name,SHA string;Size int64}}
 read:=func(path string)[]byte{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return b};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 b:=read(filepath.Join(os.Getenv("ZS4553_INPUT"),"apfs.raw"));ctx:=context.Background();wh:=sha256.Sum256(b);r:=bytes.NewReader(b);var rows,values int
 for _,xid:=range []uint64{2,3,4}{var q struct{FileSHA string;VolumeBlock,FSBlock uint64;VolumeSHA,FSSHA string;Rows []row};raw:=read(fmt.Sprintf("/tmp/zs-resume/studies/4564/out/xid%d.json",xid));if e:=json.Unmarshal(raw,&q);e!=nil{t.Fatal(e)};if wh!=id(q.FileSHA){t.Fatal("source identity")};d,e:=BuildAPFSCheckpointDirectoryAt(ctx,r,int64(len(b)),wh,xid,int64(len(b)),1<<20,1000,100,1000,1000);if e!=nil{t.Fatal(xid,e)};if d.Bootstrap.XID!=4||d.Chosen.XID!=xid||d.VolumeBlock!=q.VolumeBlock||d.FSBlock!=q.FSBlock||d.VolumeSHA!=id(q.VolumeSHA)||d.FSSHA!=id(q.FSSHA){t.Fatal("historical root identity",xid)}
  fs,e:=BuildAPFSSingleLeafDirectory(ctx,r,d,1<<20,1<<20,4096,1000,1000,1000,20);if e!=nil||len(fs.Rows)!=len(q.Rows){t.Fatal("historical tree",xid,e)};by:=map[string]APFSFileReceipt{};for _,v:=range fs.Rows{by[v.Path]=v}
  check:=func(v *APFSValueReceipt,n int64,hash string){if v==nil||v.Size!=n||v.SHA!=id(hash){t.Fatal("historical value proof")};z,e:=ReadAPFSValueRange(ctx,r,fs,v,0,n,n,4096);if e!=nil||sha256.Sum256(z)!=id(hash){t.Fatal("historical external value",e)};values++}
  for _,v:=range q.Rows{a,ok:=by[v.Path];if !ok||a.Inode!=v.Inode||a.Parent!=v.Parent||a.Mode!=v.Mode||len(a.Xattrs)!=len(v.Xattrs){t.Fatal("historical name or identity",xid,v.Path)};if v.SHA!=""{check(a.Value,v.Size,v.SHA)};for _,x:=range v.Xattrs{found:=false;for _,y:=range a.Xattrs{if x.Name==y.Name{check(&y.Value,x.Size,x.SHA);found=true}};if !found{t.Fatal("historical xattr")}};rows++}
 }
 for _,xid:=range []uint64{0,1,5,100}{if d,e:=BuildAPFSCheckpointDirectoryAt(ctx,r,int64(len(b)),wh,xid,int64(len(b)),1<<20,1000,100,1000,1000);e==nil||d!=nil{t.Fatal("missing/no-volume transaction")}}
 if rows!=23||values!=22{t.Fatal("inventory",rows,values)};t.Logf("actual historical checkpoint roots=3 tree rows=%d exact values=%d; xid2 empty, xid3/4 identical tree root",rows,values)
}
