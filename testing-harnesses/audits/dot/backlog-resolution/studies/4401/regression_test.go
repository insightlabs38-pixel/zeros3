package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"math";"os";"path/filepath";"testing")
type gribCountReader4401 struct{r *bytes.Reader;bytes int64}
func(r *gribCountReader4401)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);r.bytes+=int64(n);return n,e}
func TestBacklogNativeGRIBSpatialPages4401(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA,MissingSHA,ValueSHA string;WireOffset,WireBytes,Points,Missing,LengthRef,LengthInc,LastLength int64;Groups,RefBits,WidthRef,WidthBits,LengthBits,Mode,Order,Extra,Binary,Decimal int;Ref float64;DescriptorBytes int64}
 items:=map[string]item{};dirs:=map[string]string{}
 for _,a:=range []struct{study,env string}{{"4384","ZS4383_INPUT"},{"4387","ZS4386_INPUT"}}{b,e:=os.ReadFile("/tmp/zs-resume/studies/"+a.study+"/out/result.json");must(e);var p struct{Rows []item};must(json.Unmarshal(b,&p));for _,q:=range p.Rows{if q.Order>0{items[q.File]=q;dirs[q.File]=os.Getenv(a.env)}}}
 var panel struct{Rows []struct{File string;Arms []struct{PageGroups,Pages,DirectoryBytes int;DirectorySHA string;Results []struct{Lo,Hi,WireRead,Work int64;SHA string}}}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4400/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 digest:=func(v []float64)[32]byte{h:=sha256.New();var tmp [8]byte;for _,x:=range v{binary.BigEndian.PutUint64(tmp[:],math.Float64bits(x));h.Write(tmp[:])};var r [32]byte;copy(r[:],h.Sum(nil));return r}
 n:=0;var volume,work,points int64
 for i,r:=range panel.Rows{
  q:=items[r.File];raw,e:=os.ReadFile(filepath.Join(dirs[r.File],r.File));must(e);if sha256.Sum256(raw)!=id(q.SourceSHA){t.Fatal("source")};wire:=raw[q.WireOffset:q.WireOffset+q.WireBytes];p:=GRIBComplexPacking{q.Points,q.Groups,q.RefBits,q.WidthRef,q.WidthBits,q.LengthBits,q.LengthRef,q.LengthInc,q.LastLength,q.Mode,q.Order,q.Extra,q.Binary,q.Decimal,q.Ref,9999}
  desc:=q.DescriptorBytes+int64((q.Order+1)*q.Extra)
  for _,a:=range r.Arms{
   d,e:=BuildGRIBSpatialPageDirectory(ctx,wire,p,id(q.WireSHA),id(q.CodeSHA),id(q.MissingSHA),id(q.ValueSHA),a.PageGroups,q.Groups,a.Pages,q.WireBytes,desc,q.Points);must(e);ser:=d.MarshalBinary();if len(ser)!=a.DirectoryBytes||sha256.Sum256(ser)!=id(a.DirectorySHA){t.Fatal("exact checkpoint directory",r.File,a.PageGroups)}
   reopened,e:=OpenGRIBSpatialPageDirectory(ctx,wire[:desc],ser,p,id(q.WireSHA),id(a.DirectorySHA),q.Groups,a.Pages,q.WireBytes,desc,int64(len(ser)));must(e)
   for _,s:=range a.Results{
    src:=&gribCountReader4401{r:bytes.NewReader(wire)};x,v,w,e:=reopened.ReadRange(ctx,src,s.Lo,s.Hi-s.Lo,s.WireRead,s.Work,(s.Hi-s.Lo)*13);must(e);if v!=s.WireRead||w!=s.Work||src.bytes!=v||digest(x.Values)!=id(s.SHA){t.Fatal("exact range",r.File,a.PageGroups,s.Lo,v,w,s.WireRead,s.Work)}
    if s.Hi-s.Lo==q.Points{h:=sha256.New();var b [4]byte;for _,c:=range x.Codes{binary.BigEndian.PutUint32(b[:],c);h.Write(b[:])};var hh [32]byte;copy(hh[:],h.Sum(nil));if hh!=id(q.CodeSHA)||sha256.Sum256(x.Missing)!=id(q.MissingSHA){t.Fatal("full quantized/missing proof")}}
    if i==0&&s.Work>0{src:=&gribCountReader4401{r:bytes.NewReader(wire)};if v,_,_,e:=reopened.ReadRange(ctx,src,s.Lo,s.Hi-s.Lo,s.WireRead,s.Work-1,(s.Hi-s.Lo)*13);e==nil||v.Values!=nil||src.bytes!=0{t.Fatal("recurrence budget before reads")}}
    n++;volume+=v;work+=w;points+=s.Hi-s.Lo
   }
   if i==0{
    bad:=append([]byte(nil),ser...);bad[124]^=1;if d,e:=OpenGRIBSpatialPageDirectory(ctx,wire[:desc],bad,p,id(q.WireSHA),id(a.DirectorySHA),q.Groups,a.Pages,q.WireBytes,desc,int64(len(ser)));e==nil||d!=nil{t.Fatal("checkpoint digest")}
    if d,e:=OpenGRIBComplexPageDirectory(ctx,wire[:desc],ser,p,id(q.WireSHA),id(a.DirectorySHA),q.Groups,a.Pages,q.WireBytes,desc,int64(len(ser)));e==nil||d!=nil{t.Fatal("order-zero directory rejects spatial")}
   }
  }
 }
 if n!=1704||len(panel.Rows)!=14{t.Fatal("inventory",n)}
 t.Logf("verified spatial page queries=%d exact output points=%d verified bytes=%d recurrence work=%d",n,points,volume,work)
}
