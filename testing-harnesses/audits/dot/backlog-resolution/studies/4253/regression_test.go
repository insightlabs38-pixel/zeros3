package main
import("context";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"hash";"math";"os";"path/filepath";"testing";"time")
func TestBacklogNativeFITSTESSProjection4253(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var files []struct{File,SHA string;Size,Rows,RowBytes int64;HDU int;Columns []struct{Index,Width int;Name,Code,OracleSHA,SampleSHA string;Rows,Nulls int64;SampleRows []int64}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/4252/out/result.json");must(e);must(json.Unmarshal(b,&files));if len(files)!=3{t.Fatal("inventory")}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();w,e:=s.fileTreeNew();must(e);hashes:=make([][32]byte,len(files))
 for i,f:=range files{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4252_INPUT"),f.File));must(e);hashes[i]=sha256.Sum256(b);if fmt.Sprintf("%x",hashes[i])!=f.SHA||int64(len(b))!=f.Size{t.Fatal("source")};op:=FileTreeOp{Op:"put",Path:"/"+f.File,Data:b};must(w.Apply(&op))}
 root,e:=w.Commit();must(e);must(w.Close())
 limits:=FITSPhysicalLimits{SourceBytes:32<<20,HeaderBytes:1<<20,DataBytes:32<<20,ReadBytes:2<<20,HDUs:200,Axes:999}
 batch:=FITSNumericBatchLimits{Rows:4096,Values:100000,ReadBytes:2<<20,WindowBytes:1<<20};count,nulls,calls,logical,samples:=int64(0),int64(0),int64(0),int64(0),int64(0)
 emit:=func(h hash.Hash,z FITSNumericValue){var b [9]byte;if z.Null{b[0]=1}else{if !z.PhysicalValid{t.Fatal("finite scientific cell")};binary.BigEndian.PutUint64(b[1:],math.Float64bits(z.Physical))};h.Write(b[:])}
 for i,f:=range files{v,e:=s.FileTreeOpenFITSPhysical(ctx,root.Tree,root.Gen,"/"+f.File,root.Commitment(),hashes[i],f.Size,limits);must(e);tb,e:=v.BinaryTable(ctx,f.HDU,999);must(e);if tb.Rows()!=f.Rows||tb.Columns()!=20{t.Fatal("table geometry")}
  cols:=make([]int,20);digests:=make([]hash.Hash,20);nc:=make([]int64,20);for j:=range cols{cols[j]=j;digests[j]=sha256.New()}
  p,e:=tb.NumericProjection(ctx,cols,20,1<<20);must(e);start:=time.Now();var localCalls,localBytes int64
  for base:=int64(0);base<f.Rows;{n:=min(int64(4096),f.Rows-base);ord:=make([]int64,n);for j:=range ord{ord[j]=base+int64(j)}
   c,r,e:=p.ProjectRows(ctx,ord,batch);must(e);if r.Rows!=len(ord)||r.Values!=n*20||r.ReadCalls!=1||r.ReadBytes!=n*f.RowBytes{t.Fatal("batch geometry",r)}
   for j,x:=range c{if x.Column!=j||x.Repeat!=1||len(x.Values)!=len(ord){t.Fatal("column geometry")};for _,z:=range x.Values{emit(digests[j],z);if z.Null{nc[j]++;nulls++};count++}}
   localCalls+=int64(r.ReadCalls);localBytes+=r.ReadBytes;base+=n
  }
  for j,h:=range digests{if fmt.Sprintf("%x",h.Sum(nil))!=f.Columns[j].OracleSHA||nc[j]!=f.Columns[j].Nulls{t.Fatal("full independent oracle",f.File,j)}}
  t.Logf("actual full table %s rows=%d values=%d rawBytes=%d groupedCalls=%d scalarCalls=%d wallNS=%d",f.File,f.Rows,f.Rows*20,localBytes,localCalls,f.Rows*20,time.Since(start).Nanoseconds());calls+=localCalls;logical+=localBytes
  for j,x:=range f.Columns{one,e:=tb.NumericProjection(ctx,[]int{j},1,1<<20);must(e);out,r,e:=one.ProjectRows(ctx,x.SampleRows,batch);must(e);h:=sha256.New();for _,z:=range out[0].Values{emit(h,z);samples++};if fmt.Sprintf("%x",h.Sum(nil))!=x.SampleSHA||r.Rows!=len(x.SampleRows){t.Fatal("independent selected sample",f.File,j)}}
  // Mixed columns, duplicated/out-of-order rows and column aliases.
  idx:=[]int{9,0,9,7};q,e:=tb.NumericProjection(ctx,idx,4,1<<20);must(e);ord:=[]int64{f.Rows-1,0,1,0,7,8,7}
  got,r,e:=q.ProjectRows(ctx,ord,batch);must(e);if r.ReadCalls!=3{t.Fatal("consecutive group count",r)}
  for j,c:=range idx{one,e:=tb.NumericColumn(ctx,c,1<<20);must(e);for k,row:=range ord{values,e:=one.ReadNumbers(ctx,row,0,1,1,8);must(e);a,b:=got[j].Values[k],values[0];if a!=b{t.Fatal("request order or duplicate",a,b)}}}
  // Bounded native matched CPU/wall panel, alternating order. The
  // genuine 4096-row region has independently verified whole-column data.
  dense:=make([]int64,4096);for j:=range dense{dense[j]=int64(j)+f.Rows/2}
  selectCols:=[]int{0,3,7,9};qp,e:=tb.NumericProjection(ctx,selectCols,4,1<<20);must(e)
  single:=make([]*FITSNumericView,len(selectCols));for j,c:=range selectCols{one,e:=tb.NumericColumn(ctx,c,1<<20);must(e);single[j]=one};scalar:=func()(string,int64){h:=sha256.New();start:=time.Now();for _,one:=range single{for _,row:=range dense{vs,e:=one.ReadNumbers(ctx,row,0,1,1,8);must(e);emit(h,vs[0])}};return fmt.Sprintf("%x",h.Sum(nil)),time.Since(start).Nanoseconds()}
  grouped:=func()(string,int64,int64){h:=sha256.New();start:=time.Now();v,r,e:=qp.ProjectRows(ctx,dense,batch);must(e);for _,c:=range v{for _,x:=range c.Values{emit(h,x)}};return fmt.Sprintf("%x",h.Sum(nil)),time.Since(start).Nanoseconds(),r.ReadBytes}
  for k:=0;k<2;k++{var a,b string;var sa,ga,source int64;if k==0{a,sa=scalar();b,ga,source=grouped()}else{b,ga,source=grouped();a,sa=scalar()};if a!=b{t.Fatal("matched selected projection")};t.Logf("actual selected %s pair=%d scalarNS=%d groupedNS=%d groupedSource=%d outputValues=%d",f.File,k,sa,ga,source,len(dense)*len(selectCols))}
  for _,bad:=range []FITSNumericBatchLimits{{Rows:0,Values:100,ReadBytes:10000,WindowBytes:1024},{Rows:10,Values:1,ReadBytes:10000,WindowBytes:1024},{Rows:10,Values:100,ReadBytes:1,WindowBytes:1024},{Rows:10,Values:100,ReadBytes:10000,WindowBytes:1}}{if z,r,e:=q.ProjectRows(ctx,ord,bad);e==nil||z!=nil||r!=(FITSNumericBatchReceipt{}){t.Fatal("batch bounds")}}
  if z,r,e:=q.ProjectRows(ctx,[]int64{f.Rows},batch);e==nil||z!=nil||r!=(FITSNumericBatchReceipt{}){t.Fatal("row bounds")}
  cx,stop:=context.WithCancel(ctx);stop();if z,_,e:=q.ProjectRows(cx,ord,batch);e==nil||z!=nil{t.Fatal("cancel")};must(v.Close());if _,_,e:=q.ProjectRows(ctx,nil,batch);e==nil{t.Fatal("closed")}
 }
 if count!=3011280||nulls!=822795||samples!=15627{t.Fatal("accounting",count,nulls,samples)}
 t.Logf("actual TESS full values=%d nulls=%d sampled=%d readCalls=%d logicalBytes=%d",count,nulls,samples,calls,logical)
}
