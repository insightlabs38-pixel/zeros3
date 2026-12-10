package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "testing"
)
func TestMA1124PageColumnServing(t *testing.T){
 l:=newAuthLab(t)
 type span struct{a,n int}
 var all [][]byte;var probes [][]span
 for i,name:=range []string{"c512-snappy","c768-none","c12-snappy"}{
  d,e:=os.ReadFile("../../ma1122/fixtures/"+name+".parquet");mustOK(t,e)
  k:=fmt.Sprintf("c%d.parquet",i);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not exact Parquet",i)}
  _,rec,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  out:=[]span{};single,cross:=0,0
  for j,z:=range rec.Segs{
   if (z.Kind!=repPQSegData&&z.Kind!=repPQSegDict)||z.Total<8{continue}
   if j%3==1&&single<80{
    out=append(out,span{int(z.Off)+3,min(4096,int(z.Total-3))});single++
   }
   if j+1<len(rec.Segs)&&rec.Segs[j+1].Total>0&&cross<16{
    out=append(out,span{int(z.Off+z.Total)-4,4+min(120,int(rec.Segs[j+1].Total))});cross++
   }
  }
  if single<12||cross!=16{t.Fatal("insufficient source variation",i,single,cross)}
  base:=repPQnewDecoder(rec,c.structuredGet,repStructuredParquetLimits())
  narrow:=repPQnewDecoderForSpan(rec,c.structuredGet,repStructuredParquetLimits(),len(rec.Cols)-1)
  if narrow.colBase!=len(rec.Cols)-1||len(narrow.cols)!=1||len(base.cols)!=len(rec.Cols)||narrow.cols[0].spec!=base.cols[narrow.colBase].spec{t.Fatal("column state mismatch",i)}
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  all=append(all,d);probes=append(probes,out)
 }
 l.reclaim();read:=gf2SignedReader(t,l);n:=0
 for i,d:=range all{
  k:=fmt.Sprintf("c%d.parquet",i)
  for _,z:=range probes[i]{if b:=read(k,z.a,z.n);!bytes.Equal(b,d[z.a:z.a+z.n]){t.Fatal("signed range changed",i,z)};n++}
  if !bytes.Equal(read(k,0,0),d){t.Fatal("whole differs",i)}
 }
 l.verifyOK("one-column serving")
 l.close()
 t.Logf("signed_ranges=%d whole_files=%d",n,len(all))
}
