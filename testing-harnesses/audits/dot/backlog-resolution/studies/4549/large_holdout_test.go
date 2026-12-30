package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"testing";"path/filepath";"fmt")
type ntfs4546Count struct{r io.ReaderAt;read int64;change int64}
func (n *ntfs4546Count) ReadAt(p []byte,o int64)(int,error){k,e:=n.r.ReadAt(p,o);n.read+=int64(k);if n.change>=o&&n.change<o+int64(k){p[n.change-o]^=1};return k,e}
func TestNTFSSelected4546(t *testing.T){
 type run struct{Logical,Bytes int64;Offset *int64}
 type stream struct{Name,SHA string;Nonresident bool;Size,Init,Offset int64;Runs []run}
 type row struct{Cluster,Sector,RecordBytes,MFTSize int64;FileSHA string;MFTRuns []run;Records []struct{Inode uint64;Name,RecordSHA string;Streams []stream}}
 read:=func(path string)[]byte{b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return b};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};ctx:=context.Background();files,streams,resident:=0,0,0;var logical,physical,queries int64
 for _,panel:=range []struct{ID,Env string}{{"4541","ZS4540_INPUT"},{"4543","ZS4542_INPUT"},{"4545","ZS4544_INPUT"}}{var m struct{Rows []row};if e:=json.Unmarshal(read("/tmp/zs-resume/studies/"+panel.ID+"/out/result.json"),&m);e!=nil{t.Fatal(e)}
 for _,q:=range m.Rows{path:=fmt.Sprintf("c%d/source.ntfs",q.Cluster);if panel.ID=="4543"{path=fmt.Sprintf("s4096c%d/source.ntfs",q.Cluster)}else if panel.ID=="4545"{path="sparse/source.ntfs"};f,e:=os.Open(filepath.Join(os.Getenv(panel.Env),path));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA)
  var selectors []NTFSStreamSelector;var expected []stream;var recSHA [][32]byte
  for _,r:=range q.Records{for _,v:=range r.Streams{selectors=append(selectors,NTFSStreamSelector{r.Inode,5,r.Name,v.Name});expected=append(expected,v);recSHA=append(recSHA,id(r.RecordSHA))}}
  d,e:=BuildNTFSSelectedDirectory(ctx,f,st.Size(),wh,selectors,st.Size(),1<<20,32<<20,4096,1000,1000,10000,10000);if e!=nil{t.Fatal(panel.ID,q.Cluster,e)};if d.SourceSHA!=wh||d.SectorBytes!=q.Sector||d.ClusterBytes!=q.Cluster||d.RecordBytes!=q.RecordBytes||d.MFTSize!=q.MFTSize||len(d.Streams)!=len(expected)||len(d.MFTRuns)!=len(q.MFTRuns){t.Fatal("directory geometry")}
  for i,v:=range expected{a:=d.Streams[i];if a.RecordSHA!=recSHA[i]||a.Size!=v.Size||a.Resident==v.Nonresident||len(a.Runs)!=len(v.Runs){t.Fatal("stream identity",panel.ID,i)};if a.Resident{resident++;if a.ResidentOffset!=v.Offset{t.Fatal("resident offset")}}else{if a.Initialized!=v.Init{t.Fatal("initialized extent")};for j,r:=range v.Runs{p:=a.Runs[j];off:=int64(-1);if r.Offset!=nil{off=*r.Offset};if p.Logical!=r.Logical||p.Offset!=off||p.Bytes!=r.Bytes{t.Fatal("run identity")}}}
   full,e:=ReadNTFSSelectedRange(ctx,f,d,i,0,a.Size,a.Size,32<<20);if e!=nil||sha256.Sum256(full)!=id(v.SHA){t.Fatal("external exact stream",panel.ID,i,e)};logical+=a.Size;streams++
   if a.Size==0{continue};for j:=int64(0);j<24;j++{off:=(j*311+j*j*19)%a.Size;n:=min(19+j*13,a.Size-off);r:=&ntfs4546Count{r:f,change:-1};z,e:=ReadNTFSSelectedRange(ctx,r,d,i,off,n,n,8192);if e!=nil||!bytes.Equal(z,full[off:off+n]){t.Fatal("selected range",panel.ID,i,j,e)};if r.read>8192{t.Fatal("physical read budget")};if r.read>0{deny:=&ntfs4546Count{r:f,change:-1};if z,e:=ReadNTFSSelectedRange(ctx,deny,d,i,off,n,n,r.read-1);e==nil||z!=nil||deny.read!=0{t.Fatal("physical budget precheck")}};physical+=r.read;queries++}
   if panel.ID=="4545"{if len(a.Pages)!=1||a.Pages[0].Bytes!=113{t.Fatal("sparse page footprint")};z:=&ntfs4546Count{r:f,change:-1};p,e:=ReadNTFSSelectedRange(ctx,z,d,i,2097152,4096,4096,0);if e!=nil||z.read!=0||!bytes.Equal(p,make([]byte,4096)){t.Fatal("sparse zero read",e)}}
   if !a.Resident&&len(a.Pages)>0{p:=a.Pages[0];bad:=&ntfs4546Count{r:f,change:p.Offset};if z,e:=ReadNTFSSelectedRange(ctx,bad,d,i,p.Logical,1,1,p.Bytes);e==nil||z!=nil{t.Fatal("selected page proof")}}
  }
  f.Close();files++
 }}
 if files!=5||streams!=29||logical!=6542416||resident!=18{t.Fatal("inventory",files,streams,logical,resident)};t.Logf("actual files=%d streams=%d logical=%d resident=%d exact selected queries=%d physical=%d",files,streams,logical,resident,queries,physical)
}
