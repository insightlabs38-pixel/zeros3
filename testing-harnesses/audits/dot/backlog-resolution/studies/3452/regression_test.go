package main
import("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"io/fs";"os";"path/filepath";"testing";"time")
func TestBacklogNativeExFATProjection3452(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Attr uint16;Size,Valid int64}
 var data struct{Records []row};b,e:=os.ReadFile("/tmp/zs-resume/studies/3440/out/receipt-a.json");must(e);must(json.Unmarshal(b,&data));if len(data.Records)!=10{t.Fatal("reference")}
 var tail struct{Logical,Valid int64;ExpectedSHA string `json:"expected_sha"`};b,e=os.ReadFile("/tmp/zs-resume/studies/3442/out/result.json");must(e);must(json.Unmarshal(b,&tail))
 type kept struct{res ExFATProjectionResult;rows []row;attrs map[string][]byte;mtimes map[string]time.Time}
 store:=t.TempDir();s,e:=OpenStore(store);must(e);var all []kept
 verify:=func(s *Store,k kept){r,e:=s.FileTreeOpenReader(k.res.Tree,k.res.Generation);must(e);defer r.Close()
  for _,x:=range k.rows{n,e:=r.Stat(x.Path);must(e);dir:=x.Attr&16!=0;if (n.Type==fs.ModeDir)!=dir||!dir&&n.Size!=x.Size||!n.Mtime.Equal(k.mtimes[x.Path]){t.Fatal("namespace/mtime",x.Path,n,x)}
   a,e:=r.Xattrs(x.Path);must(e);if len(a)!=1||a[0].Name!="user.zeros3.exfat.entry.v1"||!bytes.Equal(a[0].Value,k.attrs[x.Path]){t.Fatal("raw metadata",x.Path)}
   if dir{continue};f,e:=r.Open(x.Path);must(e);h:=sha256.New();z,e:=io.Copy(h,io.NewSectionReader(f,0,x.Size));must(e);if z!=x.Size||fmt.Sprintf("%x",h.Sum(nil))!=x.SHA{t.Fatal("exact logical file",x.Path)}
   if x.Valid<x.Size{p:=make([]byte,x.Size-x.Valid);z,e:=f.ReadAt(p,x.Valid);must(e);if int64(z)!=int64(len(p))||!bytes.Equal(p,make([]byte,len(p))){t.Fatal("zero tail")};var stored int64;must(f.Extents(func(e FileTreeExtent)error{stored+=e.Len;return nil}));if stored>x.Valid+int64(volDefaultBlock){t.Fatal("undefined tail mapped",stored,x.Valid)}}
  }
 }
 root:="/workspace/scratch/59970b1bf780/zs-exfat3435"
 for i,name:=range []string{"actual3440a/actual.img","valid-tail3442.img"}{
  rows:=append([]row(nil),data.Records...);if i==1{for j:=range rows{if rows[j].Path=="/Long café 漢字 ★.bin"{rows[j].Valid=tail.Valid;rows[j].SHA=tail.ExpectedSHA}}}
  p:=filepath.Join(root,name);vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);v,e:=s.VolumeOpenExFAT(vr.Volume,vr.Gen,0,0);must(e);attrs:=map[string][]byte{};mtimes:=map[string]time.Time{};var logical,valid int64
  for _,r:=range rows{n,e:=v.Lookup(r.Path);must(e);attrs[r.Path]=exfatProjectionMetadata(n);mtimes[r.Path],_=exfatProjectionMtime(n);if r.Attr&16==0{logical+=r.Size;valid+=r.Valid}}
  out,e:=s.ProjectExFAT(vr.Volume,vr.Gen,ExFATProjectionOptions{Verify:true});must(e);if out.LogicalBytes!=logical||out.ValidBytes!=valid||out.ZeroBytes!=logical-valid||out.VerifiedBytes!=logical{t.Fatal("exact projection receipt",out)}
  k:=kept{out,rows,attrs,mtimes};verify(s,k);all=append(all,k)
  must(v.Close());must(s.VolumeDelete(vr.Volume));t.Logf("actual %s logical=%d valid=%d zero=%d named=%d copied=%d verified=%d",name,out.LogicalBytes,out.ValidBytes,out.ZeroBytes,out.NamedBytes,out.CopiedBytes,out.VerifiedBytes)
 }
 // UTC offsets are signed quarter-hours, and invalid/unknown time is not guessed.
 n:=ExFATNode{Modification:uint32(2021-1980)<<25|1<<21|7<<16|1<<11|13<<5|10,ModificationTenths:105,ModificationUTCOffset:0x80|0x7c}
 got,ok:=exfatProjectionMtime(n);if !ok||!got.Equal(time.Date(2021,1,7,2,13,21,50000000,time.UTC)){t.Fatal("explicit UTC offset",got,ok)}
 n.ModificationUTCOffset=0;if _,ok=exfatProjectionMtime(n);ok{t.Fatal("unknown timezone invented")}
 must(s.Close());s,e=OpenStore(store);must(e);defer s.Close();for _,x:=range all{verify(s,x)};r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
