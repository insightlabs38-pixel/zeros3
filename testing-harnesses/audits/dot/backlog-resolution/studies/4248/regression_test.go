package main
import("context";"crypto/sha256";"encoding/binary";"encoding/hex";"encoding/json";"fmt";"math";"os";"path/filepath";"strconv";"testing")
func TestBacklogNativeFITSNumeric4248(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var actual struct{Columns []struct{File,SourceSHA,Type,Scale,Zero string;HDU,Column int;Repeat int64;Selected []struct{Row,Values int64;OracleSHA string}}}
 var boundary []struct{Column int;Type,Scale,Zero string;Rows []struct{Row int64;Raw,DeclaredFloat,ExactUnsigned string;SpecNull bool;OracleNull bool}}
 var control struct{File,SHA string;Bytes int64}
 var variable struct{Tables []struct{File,SourceSHA string;HDU int;Columns []struct{Index int;Code,Element string};Descriptors []struct{Row int64;Col int;Count,Size int64;SHA string}}}
 read:=func(p string,v any){b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 read("/tmp/zs-resume/studies/4246/out/result.json",&actual);read("/tmp/zs-resume/studies/4247/out/semantic.json",&boundary);read("/tmp/zs-resume/studies/4247/out/result.json",&control);read("/tmp/zs-resume/studies/4180/out/result.json",&variable)
 if len(actual.Columns)!=174||len(boundary)!=9{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e)
 type source struct{path string;hash [32]byte;size int64}
 files:=map[string]source{}
 add:=func(dir,file,sha string){if _,ok:=files[file];ok{return};b,e:=os.ReadFile(filepath.Join(dir,file));must(e);h:=sha256.Sum256(b);if fmt.Sprintf("%x",h)!=sha{t.Fatal("source")};p:=fmt.Sprintf("/source-%d",len(files));op:=FileTreeOp{Op:"put",Path:p,Data:b};must(w.Apply(&op));files[file]=source{p,h,int64(len(b))}}
 dir:=func(file string)string{if file=="q-derived.fits"{return os.Getenv("ZS4180_FIXTURES")};return os.Getenv("ZS4178_FIXTURES")}
 for _,c:=range actual.Columns{add(dir(c.File),c.File,c.SourceSHA)};for _,f:=range variable.Tables{add(dir(f.File),f.File,f.SourceSHA)};add(os.Getenv("ZS4247_INPUT"),control.File,control.SHA)
 root,e:=w.Commit();must(e);must(w.Close());limits:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 open:=func(file string,hdu int)(*FITSPhysicalView,*FITSBinaryTableView){q:=files[file];v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,q.path,root.Commitment(),q.hash,q.size,limits);must(e);b,e:=v.BinaryTable(ctx,hdu,999);must(e);return v,b}
 count:=0
 for _,c:=range actual.Columns{v,tb:=open(c.File,c.HDU);col,e:=tb.NumericColumn(ctx,c.Column,1<<20);must(e);m:=col.Metadata();if m.Code!=c.Type[0]||m.ScaleText!=c.Scale||m.ZeroText!=c.Zero{t.Fatal("numeric metadata",c.File,c.Column)}
  for _,x:=range c.Selected{vals,e:=col.ReadNumbers(ctx,x.Row,0,x.Values,4096,1<<20);must(e);h:=sha256.New();for _,z:=range vals{var p [9]byte;if z.Null{p[0]=1}else{if !z.PhysicalValid{t.Fatal("real finite value")};binary.BigEndian.PutUint64(p[1:],math.Float64bits(z.Physical))};h.Write(p[:]);count++};if fmt.Sprintf("%x",h.Sum(nil))!=x.OracleSHA{t.Fatal("actual independent numeric",c.File,c.Column,x.Row)}}
  must(v.Close())
 }
 v,tb:=open(control.File,1);bc:=0
 for _,c:=range boundary{col,e:=tb.NumericColumn(ctx,c.Column-1,1<<20);must(e);m:=col.Metadata();for _,x:=range c.Rows{
  vals,e:=col.ReadNumbers(ctx,x.Row,0,1,1,8);must(e);if len(vals)!=1{t.Fatal("scalar")};z:=vals[0];raw,e:=strconv.ParseUint(x.Raw,16,64);must(e);if z.Raw!=raw||z.Null!=x.SpecNull{t.Fatal("raw/null",c.Column,x.Row,z)}
  if x.ExactUnsigned!=""{u,e:=strconv.ParseUint(x.ExactUnsigned,10,64);must(e);if !z.HasUnsigned||z.Unsigned!=u||!z.PhysicalValid||math.Float64bits(z.Physical)!=math.Float64bits(float64(u)){t.Fatal("unsigned exact")}}
  if m.Code=='E'||m.Code=='D'{
   var value float64;if m.Code=='E'{value=float64(math.Float32frombits(uint32(raw)))}else{value=math.Float64frombits(raw)}
   switch{
   case math.IsNaN(value):if z.Class!="nan"||z.PhysicalValid{t.Fatal("nan")}
   case math.IsInf(value,0):if z.Class!="infinity"||z.PhysicalValid||z.Null{t.Fatal("infinity")}
   case m.Scale==1&&m.Zero==0:if !z.PhysicalValid||math.Float64bits(z.Physical)!=math.Float64bits(value){t.Fatal("raw finite/subnormal/zero")}
   default:if !z.PhysicalValid||fmt.Sprintf("%016x",math.Float64bits(z.Physical))!=x.DeclaredFloat{t.Fatal("scaled finite")}
   }
  }else if !z.Null&&x.ExactUnsigned==""{if !z.PhysicalValid||fmt.Sprintf("%016x",math.Float64bits(z.Physical))!=x.DeclaredFloat{t.Fatal("integer conversion")}}
  bc++
 }}
 if _,e:=tb.NumericColumn(ctx,0,2880);e==nil{t.Fatal("header limit")};nc,e:=tb.NumericColumn(ctx,0,1<<20);must(e);for _,q:=range [][4]int64{{0,2,2,8},{0,1,0,8},{0,1,1,0}}{if _,e:=nc.ReadNumbers(ctx,0,q[0],q[1],q[2],q[3]);e==nil{t.Fatal("selection limit")}}
 cx,cancel:=context.WithCancel(ctx);cancel();if _,e:=nc.ReadNumbers(cx,0,0,1,1,8);e==nil{t.Fatal("cancel")};must(v.Close());if _,e:=nc.ReadNumbers(ctx,0,0,1,1,8);e==nil{t.Fatal("closed")}
 // Exact bounded heap primitive bits against the older independent raw
 // P/Q source witness, without applying CFITSIO's floating normalization.
 vc:=0
 for _,f:=range variable.Tables{
  if f.File!="theap-gap.fits"&&f.File!="q-derived.fits"{continue};v,tb:=open(f.File,f.HDU)
  for _,x:=range f.Descriptors{if x.Count==0{continue};col,e:=tb.NumericColumn(ctx,x.Col,1<<20);must(e);m:=col.Metadata();n:=min(x.Count,int64(4));values,e:=col.ReadNumbers(ctx,x.Row,x.Count-n,n,4,32);must(e);raw,e:=tb.ReadVariableRange(ctx,x.Row,x.Col,x.Size-int64(m.Width)*n,int64(m.Width)*n);must(e)
   for i,z:=range values{h:=hex.EncodeToString(raw[i*m.Width:(i+1)*m.Width]);a,e:=strconv.ParseUint(h,16,64);must(e);if z.Raw!=a{t.Fatal("variable primitive raw")};vc++}
  };must(v.Close())
 }
 t.Logf("FITS numeric actual external finite=%d controlled=%d variable raw=%d",count,bc,vc)
}
