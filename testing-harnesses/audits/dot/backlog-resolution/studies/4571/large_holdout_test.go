package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"testing";"path/filepath")
type f2fs4569Count struct{r io.ReaderAt;read int64;change int64}
func(n *f2fs4569Count)ReadAt(p []byte,o int64)(int,error){k,e:=n.r.ReadAt(p,o);n.read+=int64(k);if n.change>=o&&n.change<o+int64(k){p[n.change-o]^=1};return k,e}
func TestF2FSSelected4569(t *testing.T){
 type cp struct{Block,Version uint64;Flags,Blocks,StartSum,NATBitmapBytes,SITBitmapBytes uint32;SHA string};type node struct{NID,Ino,NATBlock,NodeBlock,NodeOffset uint32;Version byte;CheckpointVersion uint64;SHA string};type run struct{Logical,Bytes int64;Offset *int64};type row struct{Inode uint32;Path,SHA string;Size int64;Inline,ExternalExact bool;Extra int;InlineOffset *int64;Links uint32;Nodes []node;Runs []run}
 var m struct{Rows []struct{Feature,File,FileSHA string;Checkpoints []cp;Chosen cp;Records []row}};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4568/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};ctx:=context.Background();files,records,disagreements:=0,0,0;var logical,queries,physical int64
 for _,q:=range m.Rows{f,e:=os.Open(filepath.Join(os.Getenv("ZS4566_INPUT"),q.File));if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);var sel []uint32;for _,r:=range q.Records{sel=append(sel,r.Inode)}
  d,e:=BuildF2FSSelectedDirectory(ctx,f,st.Size(),wh,sel,st.Size(),4<<20,32<<20,1000,1000,10000);if e!=nil{t.Fatal(q.Feature,e)};if d.SourceSHA!=wh||d.Chosen.Block!=q.Chosen.Block||d.Chosen.Version!=q.Chosen.Version||len(d.Checkpoints)!=len(q.Checkpoints)||len(d.Inodes)!=len(q.Records){t.Fatal("checkpoint selected directory")}
  for i,c:=range q.Checkpoints{v:=d.Checkpoints[i];if v.Block!=c.Block||v.Version!=c.Version||v.Flags!=c.Flags||v.Blocks!=c.Blocks||v.StartSummary!=c.StartSum||v.NATBitmapBytes!=c.NATBitmapBytes||v.SITBitmapBytes!=c.SITBitmapBytes||v.SHA!=id(c.SHA){t.Fatal("checkpoint receipt")}}
  for i,x:=range q.Records{v:=d.Inodes[i];if v.Inode!=x.Inode||v.Size!=x.Size||v.Inline!=x.Inline||v.ExtraBytes!=x.Extra||v.Links!=x.Links||len(v.Nodes)!=len(x.Nodes)||len(v.Runs)!=len(x.Runs){t.Fatal("inode geometry",q.Feature,i)};if x.InlineOffset!=nil&&v.InlineOffset!=*x.InlineOffset{t.Fatal("inline offset")}
   for i,p:=range x.Nodes{a:=v.Nodes[i];if a.NID!=p.NID||a.Inode!=p.Ino||a.NATBlock!=p.NATBlock||a.NodeBlock!=p.NodeBlock||a.NodeOffset!=p.NodeOffset||a.Version!=p.Version||a.CheckpointVersion!=p.CheckpointVersion||a.SHA!=id(p.SHA){t.Fatal("NAT node proof")}}
   for i,p:=range x.Runs{a:=v.Runs[i];off:=int64(-1);if p.Offset!=nil{off=*p.Offset};if a.Logical!=p.Logical||a.Offset!=off||a.Bytes!=p.Bytes{t.Fatal("physical run")}}
   full,e:=ReadF2FSSelectedRange(ctx,f,d,i,0,v.Size,v.Size,32<<20);if e!=nil||sha256.Sum256(full)!=id(x.SHA){t.Fatal("actual selected source",q.Feature,x.Path,e)};if !x.ExternalExact{disagreements++}
   if v.Size>0{for j:=int64(0);j<24;j++{off:=(j*137+j*j*41)%v.Size;n:=min(23+j*13,v.Size-off);a:=&f2fs4569Count{r:f,change:-1};z,e:=ReadF2FSSelectedRange(ctx,a,d,i,off,n,n,8192);if e!=nil||!bytes.Equal(z,full[off:off+n]){t.Fatal("selected exact range",e)};if a.read>0{deny:=&f2fs4569Count{r:f,change:-1};if z,e:=ReadF2FSSelectedRange(ctx,deny,d,i,off,n,n,a.read-1);e==nil||z!=nil||deny.read!=0{t.Fatal("physical budget")}};physical+=a.read;queries++}}
   logical+=v.Size;records++
  };f.Close();files++
 }
 if files!=2||records!=10||logical!=12584604||disagreements!=2||queries!=192{t.Fatal("inventory",files,records,logical,disagreements,queries)};t.Logf("actual files=%d inode payloads=%d logical=%d selected=%d physical=%d independently resolved external inline disagreements=%d",files,records,logical,queries,physical,disagreements)
}
