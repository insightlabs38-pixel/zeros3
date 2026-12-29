package main
import("bytes";"os";"path/filepath";"testing")
func TestBacklogNativeComposeFSWhiteout3509(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 d:="/workspace/scratch/59970b1bf780/zs-composefs3503";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 for _,tag:=range []string{"links","whiteout"}{vr,e:=s.VolumeImportFile(filepath.Join(d,"declared-"+tag+"-a.cfs"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenComposeFSMetadata(vr.Volume,vr.Gen,0,0);must(e);a,e:=v.Lookup("/large.bin");must(e);b,e:=v.Lookup("/nested/hard.bin");must(e);if a.NID!=b.NID||a.Links!=2||b.Links!=2{t.Fatal("actual explicit hardlinks")};r,e:=v.Lookup("/");must(e);if r.HasWhiteouts!=(tag=="whiteout"){t.Fatal("actual parent whiteout marker",r)}
  if tag=="whiteout"{n,e:=v.Lookup("/obsolete");must(e);if !n.Whiteout||n.Mode&0xf000!=0x2000||n.Size!=0||n.External()||len(n.Xattrs())!=0{t.Fatal("escaped whiteout interpreted as regular",n)};if q,e:=v.OpenInline("/obsolete");e==nil||q!=nil{t.Fatal("logical whiteout exposed as data")};seen:=false;must(v.ListDir(r.NID,func(d EROFSDirEntry)error{if d.Name=="obsolete"{seen=true;if d.Type!=3{t.Fatal("logical directory type wrong",d)}};return nil}));if !seen{t.Fatal("whiteout missing")}}else if _,e:=v.Lookup("/obsolete");!os.IsNotExist(e){t.Fatal("version0 invented whiteout",e)}
  if _,e:=v.Lookup("/00");e==nil{t.Fatal("synthetic object-prefix whiteout visible")};must(v.Close())
 }
 original,e:=os.ReadFile(filepath.Join(d,"declared-whiteout-a.cfs"));must(e)
 for _,name:=range []string{"overlay.whiteout","overlay.whiteouts"}{
  bad:=bytes.Clone(original);needle:=append([]byte{byte(len(name)),1,0,0},[]byte(name)...);at:=bytes.Index(bad,needle);if at<0||bytes.Count(bad,needle)!=1{t.Fatal("actual marker extent",name)};bad[at+len(needle)-1]='X'
  v,e:=OpenComposeFSMetadata(bytes.NewReader(bad),int64(len(bad)),0,0);if e==nil{q,e:=v.Lookup("/obsolete");if e==nil{v.Close();t.Fatal("damaged marker accepted",name,q)};must(v.Close())}
 }

}
