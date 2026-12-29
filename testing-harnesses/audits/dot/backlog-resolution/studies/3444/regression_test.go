package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"testing")
func TestBacklogNativeExFATValidTail3444(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var expected struct{Logical,Valid int64;ExpectedSHA string `json:"expected_sha"`;PhysicalSHA string `json:"physical_sha"`}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3442/out/result.json");must(e);must(json.Unmarshal(b,&expected));if expected.Logical!=20000||expected.Valid!=9216{t.Fatal("actual controlled reference")}
 p:="/workspace/scratch/59970b1bf780/zs-exfat3435/valid-tail3442.img";f,e:=os.Open(p);must(e);defer f.Close();st,e:=f.Stat();must(e);v,e:=OpenExFAT(f,st.Size(),0,0);must(e)
 check:=func(v *ExFATView){f,e:=v.OpenFile("/Long café 漢字 ★.bin");must(e);n:=f.Info();if n.Size!=expected.Logical||n.ValidSize!=expected.Valid{t.Fatal("logical versus valid",n)}
  h:=sha256.New();written,e:=io.Copy(h,io.NewSectionReader(f,0,n.Size));must(e);if written!=n.Size||fmt.Sprintf("%x",h.Sum(nil))!=expected.ExpectedSHA||expected.ExpectedSHA==expected.PhysicalSHA{t.Fatal("logical zero-tail proof")}
  cross:=bytes.Repeat([]byte{0xfe},137);k,e:=f.ReadAt(cross,n.ValidSize-23);must(e);if k!=len(cross)||!bytes.Equal(cross[23:],make([]byte,114)){t.Fatal("cross valid boundary")}
  tail:=bytes.Repeat([]byte{0xfe},4096);k,e=f.ReadAt(tail,n.ValidSize+87);must(e);if k!=len(tail)||!bytes.Equal(tail,make([]byte,len(tail))){t.Fatal("selected zero-tail")}
 }
 check(v);s,e:=OpenStore(t.TempDir());must(e);defer s.Close();r,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenExFAT(r.Volume,r.Gen,0,0);must(e);defer held.Close();check(held)
 t.Logf("actual controlled exFAT valid prefix=%d logical=%d synthesized zeros=%d exact native digest",expected.Valid,expected.Logical,expected.Logical-expected.Valid)
}
