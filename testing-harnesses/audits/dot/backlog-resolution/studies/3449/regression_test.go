package main
import("crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"sync";"testing")
func TestBacklogNativeExFAT3449(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Attr uint16;NameHash uint16 `json:"name_hash"`;EntryChecksum uint16 `json:"entry_checksum"`;Size,Valid int64;Flags byte;First uint32;Runs int}
 type receipt struct{File string;Sector,Cluster int64;Clusters,Root uint32;BitmapBytes int64 `json:"bitmap_bytes"`;UpcaseBytes int64 `json:"upcase_bytes"`;UpcaseChecksum uint32 `json:"upcase_checksum"`;Records []row}
 var pub,actual receipt
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3435/out/result.json");must(e);must(json.Unmarshal(b,&pub))
 b,e=os.ReadFile("/tmp/zs-resume/studies/3440/out/receipt-a.json");must(e);must(json.Unmarshal(b,&actual))
 if len(pub.Records)!=22||len(actual.Records)!=10{t.Fatal("actual reference scope")}
 root:="/workspace/scratch/59970b1bf780/zs-exfat3435";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 verify:=func(v *ExFATView,m receipt){
  if v.sector!=m.Sector||v.cluster!=m.Cluster||v.clusters!=m.Clusters||v.root!=m.Root||v.bitmapLength!=m.BitmapBytes{t.Fatalf("geometry %s native=%d/%d/%d/%d/%d expected=%d/%d/%d/%d/%d",m.File,v.sector,v.cluster,v.clusters,v.root,v.bitmapLength,m.Sector,m.Cluster,m.Clusters,m.Root,m.BitmapBytes)}
  for _,r:=range m.Records{x,e:=v.Lookup(r.Path);must(e);if x.Attributes!=r.Attr||x.Size!=r.Size||x.ValidSize!=r.Valid||x.Flags!=r.Flags||x.FirstCluster!=r.First||x.NameHash!=r.NameHash||x.SetChecksum!=r.EntryChecksum{t.Fatal("native namespace",r.Path,x,r)}
   a,e:=v.runs(x);must(e);if len(a)!=r.Runs{t.Fatal("native physical runs",r.Path,a)}
   if x.Directory||r.SHA==""{continue}
   f,e:=v.OpenFile(r.Path);must(e);h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,r.Size));must(e);if n!=r.Size||fmt.Sprintf("%x",h.Sum(nil))!=r.SHA{t.Fatal("exact native data",r.Path)}
   if r.Path=="/fragmented.bin"{if len(a)!=6{t.Fatal("real fragmented chain")};off:=a[1].Logical-19;p:=make([]byte,8193);n,e:=f.ReadAt(p,off);must(e);if n!=len(p){t.Fatal("selected range")};for i,x:=range p{if x!=byte(off+int64(i)){t.Fatal("fragmented range byte",i)}}}
  }
  var wg sync.WaitGroup;for j:=0;j<4;j++{wg.Add(1);go func(){defer wg.Done();for _,r:=range m.Records{if _,e:=v.Lookup(r.Path);e!=nil{t.Error(e)}}}()};wg.Wait()
 }
 // Public original whole disk partition offset, source data read only for nonmedia entries.
 f,e:=os.Open(filepath.Join(root,"fs.exfat"));must(e);st,e:=f.Stat();must(e);v,e:=OpenExFAT(f,st.Size(),2048*512,100352*512);must(e);verify(v,pub);must(f.Close())
 p:=filepath.Join(root,"actual3440a/actual.img");f,e=os.Open(p);must(e);st,e=f.Stat();must(e);v,e=OpenExFAT(f,st.Size(),0,0);must(e);verify(v,actual)
 x,e:=v.Lookup("/LONG CAFÉ 漢字 ★.BIN");must(e);if x.Name!="Long café 漢字 ★.bin"{t.Fatal("volume-specific Unicode casefold",x.Name)};must(f.Close())
 vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenExFAT(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held,actual)
 w,e:=s.VolumeOpenWriter(vr.Volume,vr.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{0},510);must(e);_,e=w.Commit();must(e);if q,e:=s.VolumeOpenExFAT(vr.Volume,0,0,0);e==nil{q.Close();t.Fatal("invalid newer boot accepted")};verify(held,actual)
 t.Logf("actual exFAT public records=%d, producer records=%d, 8MiB fragmented six runs; exact files, selected ranges and retained generation",len(pub.Records),len(actual.Records))
 z,e:=s.Verify(true);must(e);if !z.OK(){t.Fatal(z.Issues)}
}
