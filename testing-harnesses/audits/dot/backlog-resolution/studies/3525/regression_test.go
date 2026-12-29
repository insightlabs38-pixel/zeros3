package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing")
func TestBacklogNativeSquashXZBCJ3525(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 base:="/workspace/scratch/59970b1bf780/zs-squashfs3511"
 type row struct{Name string;Size int;Raw string `json:"raw_sha"`};var ref struct{Rows []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3524/out/producer.json");must(e);must(json.Unmarshal(b,&ref))
 for _,x:=range ref.Rows{p,e:=os.ReadFile(filepath.Join(base,"bcj3524",x.Name+".xz"));must(e);out,e:=squashXZ(p,x.Size);must(e);if len(out)!=x.Size||fmt.Sprintf("%x",sha256.Sum256(out))!=x.Raw{t.Fatal("actual BCJ XZ frame",x.Name)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();for _,name:=range []string{"xz-bcj","xz-no-bcj","xz-small-dict"}{vr,e:=s.VolumeImportFile(filepath.Join(base,name+"-a.sqfs"),VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenSquashFS(vr.Volume,vr.Gen,0,0);must(e);for _,p:=range []string{"bash","curl","grep","sed"}{f,e:=v.OpenFile("/"+p);must(e);n:=f.Info();h:=sha256.New();k,e:=io.CopyBuffer(h,io.NewSectionReader(f,0,n.Size),make([]byte,65536));must(e);raw,e:=os.ReadFile(filepath.Join(base,"bin3518",p));must(e);if k!=int64(len(raw))||fmt.Sprintf("%x",h.Sum(nil))!=fmt.Sprintf("%x",sha256.Sum256(raw)){t.Fatal("actual binary image",name,p)}};must(v.Close());t.Logf("actual native %s four binary files exact",name)}
}
