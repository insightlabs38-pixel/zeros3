package main
import(
 "bytes"
 "compress/flate"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "testing"
 "time"
)
type decisionPatch2330 struct{Index int;Old,New PoolPart}
type decisionDelta2330 struct{Base [32]byte;Header Decision;Patches []decisionPatch2330}
func TestBacklogActualDecisionValue2330(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 other1,e:=OpenStore(t.TempDir());must(e);defer other1.Close();other2,e:=OpenStore(t.TempDir());must(e);defer other2.Close()
 members:=[]DecisionMember{{Name:"first",StoreID:s.formatSnapshot().StoreID,Endpoint:"http://127.0.0.1:10101"},{Name:"second",StoreID:other1.formatSnapshot().StoreID,Endpoint:"http://127.0.0.1:10102"},{Name:"third",StoreID:other2.formatSnapshot().StoreID,Endpoint:"http://127.0.0.1:10103"}}
 cfg:=DecisionConfig{Format:decisionFormat,Name:"research-value",Members:members};cfg.Group=decisionGroup(cfg.Name,members);c:=newDecisionClient(cfg)
 var roots []*FileTreeRoot
 var want [][]byte
 write:=func(r *FileTreeRoot,p []byte)*FileTreeRoot{op:=FileTreeOp{Op:"put",Path:"source",Data:p};a,e:=s.FileTreeApply(r.Tree,FileTreeApplyOptions{Expect:r.Gen,Commitment:r.commit},func(fn func(int,*FileTreeOp)error)error{return fn(1,&op)});must(e);return a.Root}
 part:=func(r *FileTreeRoot)PoolPart{return PoolPart{Kind:"tree",ID:r.Tree,Generation:r.Gen,Commitment:fmt.Sprintf("%x",r.commit)}}
 compress:=func(b []byte)[]byte{var out bytes.Buffer;w:=xdFlateGet(flate.BestSpeed,&out);_,e=w.Write(b);must(e);must(w.Close());xdFlatePut(flate.BestSpeed,w);return out.Bytes()}
 decompress:=func(b []byte)[]byte{r:=flate.NewReader(bytes.NewReader(b));p,e:=io.ReadAll(r);must(e);must(r.Close());return p}
 for _,count:=range []int{1,64,256,1024}{
  for i:=len(roots);i<count;i++{r,e:=s.FileTreeCreate();must(e);at:=i*9973%(len(raw)-2048);p:=bytes.Clone(raw[at:at+2048]);r=write(r,p);roots=append(roots,r);want=append(want,p)}
  v:=&Decision{Members:members,Epoch:1,Writer:"first"};for _,r:=range roots{v.Roots=append(v.Roots,part(r))}
  prior,e:=c.seal(nil,nil,v,"initial");must(e)
  for _,changed:=range []int{1,8,64}{
   if changed>count{continue}
   next:=&Decision{Members:members,Epoch:1,Writer:"first",Roots:append([]PoolPart(nil),v.Roots...)}
   var patches []decisionPatch2330
   for i:=0;i<changed;i++{j:=i*13%count; // all distinct because count is power of two
    p:=append(bytes.Clone(want[j]),[]byte(fmt.Sprintf("actual revision/%d/%d",count,changed))...)
    roots[j]=write(roots[j],p);want[j]=p
    old:=next.Roots[j];next.Roots[j]=part(roots[j]);patches=append(patches,decisionPatch2330{j,old,next.Roots[j]})
   }
   wire,e:=c.seal(v,prior,next,fmt.Sprintf("change-%d",changed));must(e)
   header:=*next;header.Roots=nil;d:=decisionDelta2330{sha256.Sum256(prior),header,patches}
   db,e:=json.Marshal(d);must(e)
   recover:=func(base,encoded []byte)[]byte{
    var d decisionDelta2330;if json.Unmarshal(encoded,&d)!=nil{return nil}
    if sha256.Sum256(base)!=d.Base{return nil}
    var old Decision;if json.Unmarshal(base,&old)!=nil{return nil}
    z:=d.Header;z.Roots=append([]PoolPart(nil),old.Roots...)
    for _,p:=range d.Patches{if p.Index<0||p.Index>=len(z.Roots)||z.Roots[p.Index]!=p.Old{return nil};z.Roots[p.Index]=p.New}
    if z.check(cfg.Name,cfg.Group)!=nil{return nil};b,e:=json.Marshal(&z);must(e);return b
   }
   z:=compress(wire);dz:=compress(db);if !bytes.Equal(decompress(z),wire)||!bytes.Equal(decompress(dz),db)||!bytes.Equal(recover(prior,db),wire){t.Fatal("exact canonical native value")}
   if recover(nil,db)!=nil{t.Fatal("missing exact base accepted")}
   for rep:=0;rep<3;rep++{
    st:=time.Now();for k:=0;k<64;k++{q:=compress(wire);if !bytes.Equal(decompress(q),wire){t.Fatal("full exact roundtrip")}};fullTime:=time.Since(st)
    st=time.Now();for k:=0;k<64;k++{q:=compress(db);if decoded:=decompress(q);!bytes.Equal(decoded,db)||!bytes.Equal(recover(prior,decoded),wire){t.Fatal("delta exact canonical roundtrip")}};deltaTime:=time.Since(st)
    t.Logf("actual_roots=%d changed=%d rep=%d raw=%d full_deflate=%d delta_raw=%d delta_deflate=%d full_64=%s delta_64=%s",count,changed,rep,len(wire),len(z),len(db),len(dz),fullTime,deltaTime)
   }
   v,prior=next,wire
  }
 }
 for i,r:=range roots{rd,e:=s.FileTreeOpenReader(r.Tree,r.Gen);must(e);f,e:=rd.Open("source");must(e);p,e:=io.ReadAll(io.NewSectionReader(f,0,f.Info.Size));must(e);must(rd.Close());if !bytes.Equal(p,want[i]){t.Fatal("actual root byte proof")}}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
