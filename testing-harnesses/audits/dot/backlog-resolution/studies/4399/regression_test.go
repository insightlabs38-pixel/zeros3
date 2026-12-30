package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"math";"os";"path/filepath";"testing")
type gribCountReader4399 struct{r *bytes.Reader; bytes int64}
func(r *gribCountReader4399)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);r.bytes+=int64(n);return n,e}
func TestBacklogNativeGRIBPages4399(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);must(e);if len(b)!=32{t.Fatal("digest")};var h [32]byte;copy(h[:],b);return h}
 type item struct{File,SourceSHA,WireSHA,CodeSHA,MissingSHA,ValueSHA string;WireOffset,WireBytes,Points,Missing,LengthRef,LengthInc,LastLength int64;Groups,RefBits,WidthRef,WidthBits,LengthBits,Mode,Order,Extra,Binary,Decimal int;Ref float64;DescriptorBytes int64}
 var a item;b,e:=os.ReadFile("/tmp/zs-resume/studies/4380/out/result.json");must(e);must(json.Unmarshal(b,&a));a.Mode=1
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4374_INPUT"),a.File));must(e);if sha256.Sum256(raw)!=id(a.SourceSHA){t.Fatal("source")};wire:=raw[a.WireOffset:a.WireOffset+a.WireBytes];p:=GRIBComplexPacking{a.Points,a.Groups,a.RefBits,a.WidthRef,a.WidthBits,a.LengthBits,a.LengthRef,a.LengthInc,a.LastLength,a.Mode,a.Order,a.Extra,a.Binary,a.Decimal,a.Ref,9999}
 var panel struct{Arms []struct{PageGroups,Pages,DirectoryBytes int;DirectorySHA string;Results []struct{Lo,Hi,WireRead int64;SHA string}}}
 b,e=os.ReadFile("/tmp/zs-resume/studies/4398/out/result.json");must(e);must(json.Unmarshal(b,&panel))
 digest:=func(v []float64)[32]byte{h:=sha256.New();var a [8]byte;for _,x:=range v{binary.BigEndian.PutUint64(a[:],math.Float64bits(x));h.Write(a[:])};var x [32]byte;copy(x[:],h.Sum(nil));return x}
 n:=0;var returned,read int64
 for _,q:=range panel.Arms{
  d,e:=BuildGRIBComplexPageDirectory(ctx,wire,p,id(a.WireSHA),q.PageGroups,a.Groups,q.Pages,a.WireBytes,a.DescriptorBytes);must(e);ser:=d.MarshalBinary()
  if len(ser)!=q.DirectoryBytes||sha256.Sum256(ser)!=id(q.DirectorySHA){t.Fatal("durable independent directory",q.PageGroups,len(ser))}
  reopened,e:=OpenGRIBComplexPageDirectory(ctx,wire[:a.DescriptorBytes],ser,p,id(a.WireSHA),id(q.DirectorySHA),a.Groups,q.Pages,a.WireBytes,a.DescriptorBytes,int64(len(ser)));must(e)
  for _,r:=range q.Results{
   if r.Hi-r.Lo==a.Points&&q.PageGroups!=64{continue}
   src:=&gribCountReader4399{r:bytes.NewReader(wire)};v,volume,e:=reopened.ReadRange(ctx,src,r.Lo,r.Hi-r.Lo,r.WireRead,(r.Hi-r.Lo)*13);must(e);if volume!=r.WireRead||src.bytes!=volume||digest(v.Values)!=id(r.SHA){t.Fatal("selected exact values/read",q.PageGroups,r.Lo,volume,r.WireRead)}
   if r.Hi-r.Lo==a.Points{
    h:=sha256.New();var tmp [4]byte;for _,x:=range v.Codes{binary.BigEndian.PutUint32(tmp[:],x);h.Write(tmp[:])};var ch [32]byte;copy(ch[:],h.Sum(nil));if ch!=id(a.CodeSHA)||sha256.Sum256(v.Missing)!=id(a.MissingSHA){t.Fatal("full codes and missing mask")}
   }
   n++;returned+=r.Hi-r.Lo;read+=volume
  }
  if q.PageGroups==64{
   corrupt:=append([]byte(nil),ser...);corrupt[len(corrupt)-1]^=1;if x,e:=OpenGRIBComplexPageDirectory(ctx,wire[:a.DescriptorBytes],corrupt,p,id(a.WireSHA),id(q.DirectorySHA),a.Groups,q.Pages,a.WireBytes,a.DescriptorBytes,int64(len(ser)));e==nil||x!=nil{t.Fatal("directory identity")}
   desc:=append([]byte(nil),wire[:a.DescriptorBytes]...);desc[0]^=1;if x,e:=OpenGRIBComplexPageDirectory(ctx,desc,ser,p,id(a.WireSHA),id(q.DirectorySHA),a.Groups,q.Pages,a.WireBytes,a.DescriptorBytes,int64(len(ser)));e==nil||x!=nil{t.Fatal("descriptor identity")}
   p2:=p;p2.Reference=1;if x,e:=OpenGRIBComplexPageDirectory(ctx,wire[:a.DescriptorBytes],ser,p2,id(a.WireSHA),id(q.DirectorySHA),a.Groups,q.Pages,a.WireBytes,a.DescriptorBytes,int64(len(ser)));e==nil||x!=nil{t.Fatal("packing identity")}
   for _,pg:=range reopened.pages{if pg.hi>pg.lo&&pg.endPoint>pg.point{
    bad:=append([]byte(nil),wire...);bad[pg.lo]^=1;if x,_,e:=reopened.ReadRange(ctx,bytes.NewReader(bad),pg.point,1,pg.hi-pg.lo,13);e==nil||x.Values!=nil{t.Fatal("selected page mutation")}
    src:=&gribCountReader4399{r:bytes.NewReader(wire)};if x,_,e:=reopened.ReadRange(ctx,src,pg.point,1,0,13);e==nil||x.Values!=nil||src.bytes!=0{t.Fatal("preflight read budget")};break
   }}
  }
 }
 if n!=855||len(panel.Arms)!=7{t.Fatal("query count",n)}
 var controls struct{Rows []item};b,e=os.ReadFile("/tmp/zs-resume/studies/4387/out/result.json");must(e);must(json.Unmarshal(b,&controls))
 for _,c:=range controls.Rows{if c.Mode!=2||c.Order!=0{continue};raw,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4386_INPUT"),c.File));must(e);z:=raw[c.WireOffset:c.WireOffset+c.WireBytes];p2:=GRIBComplexPacking{c.Points,c.Groups,c.RefBits,c.WidthRef,c.WidthBits,c.LengthBits,c.LengthRef,c.LengthInc,c.LastLength,c.Mode,c.Order,c.Extra,c.Binary,c.Decimal,c.Ref,9999}
  d,e:=BuildGRIBComplexPageDirectory(ctx,z,p2,id(c.WireSHA),1,c.Groups,c.Groups,c.WireBytes,c.DescriptorBytes);must(e);v,_,e:=d.ReadRange(ctx,bytes.NewReader(z),0,c.Points,c.WireBytes+int64(c.Groups),c.Points*13);must(e);if digest(v.Values)!=id(c.ValueSHA)||sha256.Sum256(v.Missing)!=id(c.MissingSHA){t.Fatal("secondary identity")}
 }
 t.Logf("actual wave verified page queries=%d exact output points=%d logical page reads=%d",n,returned,read)
}
