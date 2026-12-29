package main
import ("bytes";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"strings";"sync";"testing")
func TestBacklogNativeFAT3434(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,Name,Alias,SHA string;Attr byte;Start uint32;Size,Entry int64;Directory bool;Runs int}
 type receipt struct{File string;Format int;Cluster int64;Records []row}
 var public,produced struct{Receipts []receipt}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3432/out/result.json");must(e);must(json.Unmarshal(b,&public))
 b,e=os.ReadFile("/tmp/zs-resume/studies/3433/out/result.json");must(e);must(json.Unmarshal(b,&produced));if len(public.Receipts)!=4||len(produced.Receipts)!=3{t.Fatal("reference scope")}
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 verify:=func(v *FATView,m receipt){
  if v.Format()!=m.Format||v.ClusterSize()!=m.Cluster{t.Fatal("FAT geometry",m.File)}
  for _,r:=range m.Records{
   x,e:=v.Lookup(r.Path);must(e);if x.Name!=r.Name||x.ShortAlias!=r.Alias||x.Attributes!=r.Attr||x.FirstCluster!=r.Start||x.Size!=r.Size||x.Directory!=r.Directory||x.EntryOffset!=r.Entry{t.Fatalf("%s %s node=%+v reference=%+v",m.File,r.Path,x,r)}
   alias:=r.Alias;if i:=strings.LastIndex(r.Path,"/");i>=0{alias=r.Path[:i+1]+alias};a,e:=v.Lookup(alias);must(e);if a.EntryOffset!=x.EntryOffset{t.Fatal("alias mismatch",alias)}
   if r.Directory{must(v.ListDir(x,func(FATNode)error{return nil}));continue}
   f,e:=v.OpenFile(r.Path);must(e);if len(f.Runs())!=r.Runs||f.Info().Size!=r.Size{t.Fatal("native file runs",r.Path,f.Runs())}
   h:=sha256.New();n,e:=io.Copy(h,io.NewSectionReader(f,0,r.Size));must(e);if n!=r.Size||fmt.Sprintf("%x",h.Sum(nil))!=r.SHA{t.Fatal("native exact file",r.Path)}
   if r.Path=="fragmented.bin"{rr:=f.Runs();if len(rr)!=7{t.Fatal("actual fragmentation")};off:=rr[1].Logical-17;p:=make([]byte,8191);k,e:=f.ReadAt(p,off);must(e);source,e:=os.Open(filepath.Join(root,"zs-fat3433/source/fragmented.bin"));must(e);q:=make([]byte,len(p));j,e:=source.ReadAt(q,off);must(e);must(source.Close());if k!=j||!bytes.Equal(p,q){t.Fatal("fragmented boundary")};rr[0].First=0;info:=f.Info();info.ShortBytes[0]=0;if f.Runs()[0].First==0||f.Info().ShortBytes[0]==0{t.Fatal("caller mutated retained metadata")}}
   if r.Size>0{q:=make([]byte,3);n,e:=f.ReadAt(q,r.Size-1);if n!=1||e!=io.EOF{t.Fatal("logical EOF",n,e)}}
  }
  var wg sync.WaitGroup;for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();for _,r:=range m.Records{if _,e:=v.Lookup(r.Path);e!=nil{t.Error(e)}}}()};wg.Wait()
 }
 all:=append(public.Receipts[:1:1],produced.Receipts...);for _,m:=range all{
  p:=filepath.Join(root,"zs-fat3433",m.File);if m.File=="fat12.raw"{p=filepath.Join(root,"zs-fat3429",m.File)}
  f,e:=os.Open(p);must(e);st,e:=f.Stat();must(e);v,e:=OpenFAT(f,st.Size(),0,0);must(e);verify(v,m)
  if m.File=="fat32.img"{
   vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e)
   held,e:=s.VolumeOpenFAT(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held,m)
   w,e:=s.VolumeOpenWriter(vr.Volume,vr.Gen);must(e);defer w.Close();_,e=w.WriteAt([]byte{0},510);must(e);_,e=w.Commit();must(e)
   if bad,e:=s.VolumeOpenFAT(vr.Volume,0,0,0);e==nil{bad.Close();t.Fatal("new invalid geometry accepted")};verify(held,m)
  }
  must(f.Close());t.Logf("actual %s FAT%d cluster=%d exact %d records",m.File,m.Format,m.Cluster,len(m.Records))
 }
 if s,e:=fatUTF16([]uint16{0xd83d,0xde00});e!=nil||s!="😀"{t.Fatal("surrogate pair",s,e)};if _,e:=fatUTF16([]uint16{0xd83d});e==nil{t.Fatal("unpaired surrogate")}
 if !fatASCIIEqual("SHORT.TXT","short.txt")||fatASCIIEqual("é","è"){t.Fatal("ASCII-only policy")}
 r,e:=s.Verify(true);must(e);if !r.OK(){t.Fatal(r.Issues)}
}
