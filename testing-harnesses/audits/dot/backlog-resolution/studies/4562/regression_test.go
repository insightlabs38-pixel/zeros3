package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"testing";"path/filepath")
type apfs4562Read struct{r *bytes.Reader;read int64}
func(a *apfs4562Read)ReadAt(p []byte,o int64)(int,error){n,e:=a.r.ReadAt(p,o);a.read+=int64(n);return n,e}
func TestAPFSLeafDirectory4562(t *testing.T){
 type extent struct{Logical,Offset,Bytes int64;SHA string};type attr struct{Name,SHA,PhysicalStatus string;Size int64;Extents []extent};type row struct{Path,SHA string;Inode,Parent uint64;Mode uint16;Size int64;Extents []extent;Xattrs []attr}
 var m struct{FileSHA string;Rows []row};raw,e:=os.ReadFile("/tmp/zs-resume/studies/4558/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)};b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4553_INPUT"),"apfs.raw"));if e!=nil{t.Fatal(e)};wh:=id(m.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b);ctx:=context.Background();d,e:=BuildAPFSCheckpointDirectory(ctx,r,int64(len(b)),wh,int64(len(b)),1<<20,1000,100,1000,1000);if e!=nil{t.Fatal(e)}
 v,e:=BuildAPFSSingleLeafDirectory(ctx,r,d,1<<20,1<<20,4096,1000,1000,1000,20);if e!=nil{t.Fatal(e)};if len(v.Rows)!=len(m.Rows)||v.RecordCount!=41{t.Fatal("directory")}
 by:=map[string]APFSFileReceipt{};for _,x:=range v.Rows{by[x.Path]=x};var logical int64;values,xattrs,queries:=0,0,0
 check:=func(p *APFSValueReceipt,size int64,sum string,ext []extent,embedded bool){if p==nil||p.Size!=size||p.SHA!=id(sum)||p.Embedded!=embedded||len(p.Pages)!=len(ext){t.Fatal("value receipt",size)};for i,w:=range ext{x:=p.Pages[i];if x.Logical!=w.Logical||x.Offset!=w.Offset||x.Bytes!=w.Bytes||x.SHA!=id(w.SHA){t.Fatal("physical extent")}};full,e:=ReadAPFSValueRange(ctx,r,v,p,0,size,size,4096);if e!=nil||sha256.Sum256(full)!=id(sum){t.Fatal("full value",e)}
  for j:=int64(0);j<12&&size>0;j++{off:=(j*13+j*j*3)%size;n:=min(int64(11+j),size-off);a:=&apfs4562Read{r:bytes.NewReader(b)};z,e:=ReadAPFSValueRange(ctx,a,v,p,off,n,n,4096);if e!=nil||!bytes.Equal(z,full[off:off+n]){t.Fatal("selected value",e)};if a.read>0{deny:=&apfs4562Read{r:bytes.NewReader(b)};if z,e:=ReadAPFSValueRange(ctx,deny,v,p,off,n,n,a.read-1);e==nil||z!=nil||deny.read!=0{t.Fatal("physical budget")}};queries++}
  if len(p.Pages)>0{a:=p.Pages[0];bad:=append([]byte(nil),b...);bad[a.Offset]^=1;if z,e:=ReadAPFSValueRange(ctx,bytes.NewReader(bad),v,p,0,1,1,a.Bytes);e==nil||z!=nil{t.Fatal("changed extent")}};logical+=size;values++
 }
 for _,q:=range m.Rows{x,ok:=by[q.Path];if !ok||x.Inode!=q.Inode||x.Parent!=q.Parent||x.Mode!=q.Mode||len(x.Xattrs)!=len(q.Xattrs){t.Fatal("namespace identity",q.Path)};if q.SHA!=""{check(x.Value,q.Size,q.SHA,q.Extents,false)}else if x.Value!=nil{t.Fatal("fabricated file data")};for _,a:=range q.Xattrs{found:=false;for _,p:=range x.Xattrs{if p.Name==a.Name{check(&p.Value,a.Size,a.SHA,a.Extents,a.PhysicalStatus=="inline-logical");xattrs++;found=true}};if !found{t.Fatal("xattr absent",a.Name)}}}
 if logical!=v.LogicalBytes||xattrs!=4||v.PageCount!=7||values!=11{t.Fatal("inventory",logical,v.LogicalBytes,xattrs,v.PageCount,values)}
 if z,e:=BuildAPFSSingleLeafDirectory(ctx,r,d,1<<20,logical-1,4096,1000,1000,1000,20);e==nil||z!=nil{t.Fatal("logical budget")};if z,e:=BuildAPFSSingleLeafDirectory(ctx,r,d,1<<20,1<<20,4096,1000,1000,6,20);e==nil||z!=nil{t.Fatal("page budget")}
 t.Logf("actual tree rows=%d record count=%d values=%d xattrs=%d pages=%d logical=%d selected=%d",len(v.Rows),v.RecordCount,values,xattrs,v.PageCount,logical,queries)
}
