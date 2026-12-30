package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"testing")
type btrfs4635Alter struct{r io.ReaderAt;at int64;changed bool}
func(a *btrfs4635Alter)ReadAt(z []byte,p int64)(int,error){n,e:=a.r.ReadAt(z,p);if a.changed&&a.at>=p&&a.at<p+int64(n){z[a.at-p]^=1};return n,e}
func TestBtrfsDataRange4635(t *testing.T){
 var m struct{Rows []struct{File,SourceSHA string;Rows []struct{Inode,Size uint64;Path,SHA string;Mode uint32;Runs []struct{Logical,Bytes uint64;Physical []int64}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4634/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();var total,reads int;var logical,physical,decoded,intOutput int64
 for _,q:=range m.Rows{if os.Getenv("ZS4635_ZLIB_ONLY")=="1"&&q.File!="zlib-single/source.btrfs"{continue};f,e:=os.Open(filepath.Join(os.Getenv("ZS4630_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};a:=&btrfs4635Alter{r:f}
 v,e:=OpenBtrfsDataView(ctx,a,st.Size(),id(q.SourceSHA),st.Size(),16<<20,100,1000,10000,10,10000);if e!=nil{t.Fatal(q.File,e)}
 seen:=map[uint64]bool{};for _,row:=range q.Rows{if row.Mode&0xf000!=0x8000&&row.Mode&0xf000!=0xa000{continue};if seen[row.Inode]{continue};seen[row.Inode]=true
 whole,receipt,e:=v.ReadInodeRange(ctx,row.Inode,0,row.Size,8<<20,16<<20,8<<20);if e!=nil||receipt.SHA!=id(row.SHA)||sha256.Sum256(whole)!=id(row.SHA){t.Fatalf("%s %s full proof %v",q.File,row.Path,e)};logical+=int64(len(whole));total++
 points:=[]uint64{0,row.Size/2,row.Size};for _,run:=range row.Runs{if run.Logical>0{points=append(points,run.Logical-1)}};for _,p:=range points{n:=min(uint64(73),row.Size-p);part,x,e:=v.ReadInodeRange(ctx,row.Inode,p,n,73,1<<20,1<<20);if e!=nil||!bytes.Equal(part,whole[p:p+n])||x.SHA!=sha256.Sum256(part){t.Fatalf("%s %s range %d %v",q.File,row.Path,p,e)};reads++;physical+=x.PhysicalBytes;decoded+=x.DecodedBytes;intOutput+=int64(len(part));if n==0&&(x.PhysicalBytes!=0||x.DecodedBytes!=0){t.Fatal("empty budget")}}
 if row.Size>0{if p,_,e:=v.ReadInodeRange(ctx,row.Inode,0,1,0,1<<20,1<<20);e==nil||p!=nil{t.Fatal("output budget")};if p,_,e:=v.ReadInodeRange(ctx,row.Inode,0,1,1,0,0);e==nil||p!=nil{t.Fatal("decode budget")}}
 if row.Path=="/large"{a.at=row.Runs[0].Physical[0];a.changed=true;if p,_,e:=v.ReadInodeRange(ctx,row.Inode,0,1,1,1<<20,1<<20);e==nil||p!=nil{t.Fatal("altered sector accepted")};a.changed=false}
 }
 f.Close()
 }
 t.Logf("original Btrfs unique values=%d logical bytes=%d selected ranges=%d returned=%d physical extent bytes=%d decoded extent bytes=%d",total,logical,reads,intOutput,physical,decoded)
}
func TestBtrfsPhysicalDirectory4633(t *testing.T){
 type chunk struct{Logical,Bytes,Type,StripeBytes uint64;Physical []uint64;SHA string};type node struct{Logical,Generation,Owner uint64;Physical []uint64;Level byte;Items uint32;SHA string};type root struct{ObjectID,Generation,DirID,Logical uint64;Refs uint32;Level byte;SHA string};type item struct{Key []uint64;SHA string;Bytes int}
 var m struct{Rows []struct{File,SourceSHA,FSID string;Generation uint64;ChecksumType uint16;NodeBytes,SectorSize int64;Supers []struct{Offset int64;SHA string;Generation uint64};Bootstrap,Chunks []chunk;ChunkNodes,RootNodes []node;Trees []struct{Root root;Nodes []node;Items []item}}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4632/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};ctx:=context.Background();var nNodes,nItems,mirrors int;var metadata int64
 chunks:=func(v []BtrfsPhysicalChunk,q []chunk){t.Helper();if len(v)!=len(q){t.Fatal("chunk count")};for i,x:=range q{a:=v[i];if a.Logical!=x.Logical||a.Bytes!=x.Bytes||a.Type!=x.Type||a.StripeBytes!=x.StripeBytes||a.SHA!=id(x.SHA)||len(a.Physical)!=len(x.Physical){t.Fatal("chunk receipt")};for j,p:=range x.Physical{if p!=a.Physical[j]{t.Fatal("physical stripe")}}}}
 nodes:=func(v []BtrfsPhysicalNode,q []node){t.Helper();if len(v)!=len(q){t.Fatal("node count")};for i,x:=range q{a:=v[i];if a.Logical!=x.Logical||a.Generation!=x.Generation||a.Owner!=x.Owner||a.Level!=x.Level||a.Items!=x.Items||a.SHA!=id(x.SHA)||len(a.Physical)!=len(x.Physical){t.Fatal("node receipt",i)};for j,p:=range x.Physical{if p!=a.Physical[j]{t.Fatal("node stripe")}};mirrors+=len(a.Physical)-1;nNodes++}}
 for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4630_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};d,e:=BuildBtrfsPhysicalDirectory(ctx,f,st.Size(),id(q.SourceSHA),st.Size(),16<<20,100,1000,10000,10);if e!=nil{t.Fatal(q.File,e)};if d.Generation!=q.Generation||d.ChecksumType!=q.ChecksumType||d.NodeBytes!=q.NodeBytes||d.SectorSize!=q.SectorSize||hex.EncodeToString(d.FSID[:])!=q.FSID||len(d.Supers)!=len(q.Supers)||len(d.Trees)!=len(q.Trees){t.Fatal("superblock identity")};for i,x:=range q.Supers{a:=d.Supers[i];if a.Offset!=x.Offset||a.Generation!=x.Generation||a.SHA!=id(x.SHA){t.Fatal("mirror proof")}}
  chunks(d.Bootstrap,q.Bootstrap);chunks(d.Chunks,q.Chunks);nodes(d.ChunkNodes,q.ChunkNodes);nodes(d.RootNodes,q.RootNodes)
  for i,x:=range q.Trees{a:=d.Trees[i];r:=a.Root;if r.ObjectID!=x.Root.ObjectID||r.Generation!=x.Root.Generation||r.DirID!=x.Root.DirID||r.Logical!=x.Root.Logical||r.Refs!=x.Root.Refs||r.Level!=x.Root.Level||r.SHA!=id(x.Root.SHA)||len(a.Items)!=len(x.Items){t.Fatal("tree root")};nodes(a.Nodes,x.Nodes);for j,v:=range x.Items{p:=a.Items[j];if len(v.Key)!=3||p.Key.Object!=v.Key[0]||uint64(p.Key.Type)!=v.Key[1]||p.Key.Offset!=v.Key[2]||len(p.Data)!=v.Bytes||p.SHA!=id(v.SHA)||sha256.Sum256(p.Data)!=id(v.SHA){t.Fatal("item proof",i,j)};nItems++}}
  if p,e:=BuildBtrfsPhysicalDirectory(ctx,f,st.Size(),id(q.SourceSHA),st.Size(),16<<20,100,1,10000,10);e==nil||p!=nil{t.Fatal("node budget")};metadata+=d.MetadataBytes;f.Close()
 }
 t.Logf("actual original single/DUP Btrfs files=%d selected metadata nodes=%d additional exact mirrors=%d item bodies=%d metadata bytes=%d",len(m.Rows),nNodes,mirrors,nItems,metadata)
}
