package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)
type arrayMeter2346 struct{ arraySrc; calls,actual int64 }
func (m *arrayMeter2346) readAt(off,n int64)([]byte,error){b,e:=m.arraySrc.readAt(off,n);m.calls++;m.actual+=int64(len(b));return b,e}
func gatherCached2346(a *arrayNode,src arraySrc,chain *arrayChain,cs,origin []int64,s arraySel,out []byte,st *arrayReadStats)error{
 if chain.ab.shard!=nil{return a.gather(src,chain,cs,origin,s,out,st)}
 var key string;var elems []byte
 if st.dec!=nil{key=fmt.Sprint(a.path,origin);elems=st.dec.get(key)}
 if elems==nil{raw,e:=src.readAt(0,src.size());if e!=nil{return e};st.Bytes+=int64(len(raw));st.Chunks++;elems,e=chain.decode(raw,cs,a.dtype);if e!=nil{return e};if st.dec!=nil{st.dec.put(key,elems)}}
 k0,n,at,step,ok:=arrayPart(s,origin,cs,a.shape)
 if ok{arrayCopy(out,s.count,k0,slices.Repeat([]int64{1},len(cs)),elems,cs,at,step,n,a.dtype.size)}
 return nil
}
func readSelMeter2346(f *arrayFiles,a *arrayNode,s arraySel,after bool)(out []byte,st ArrayReadStats,calls,actual int64,err error){
 st=ArrayReadStats{Shape:s.count,Region:s.String(),dec:f.dec}
 n:=arrayProd(s.count)*int64(a.dtype.size);if n>arrayMaxRead{return nil,st,0,0,arrayErr("selection too large")}
 out=arrayFillOf(a.fill,arrayProd(s.count))
 err=a.cellsOf(s,func(c []int64)error{src,e:=f.open(a.fileOf(c));if e!=nil||src==nil{st.Missing++;return e};st.Cells++;m:=&arrayMeter2346{arraySrc:src};origin:=make([]int64,len(c));for i:=range c{origin[i]=c[i]*a.chunk[i]}
  if after{e=gatherCached2346(a,m,a.chain,a.chunk,origin,s,out,&st)}else{e=a.gather(m,a.chain,a.chunk,origin,s,out,&st)};calls+=m.calls;actual+=m.actual;return e})
 st.Out=int64(len(out));return
}
func TestBacklogActualImmutableArrayCache2346(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 dir:="/tmp/zs-resume/studies/2346";p,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));must(e)
 var meta struct{Files map[string]string;Rows []struct{Lane,Region,SHA string;Bytes int};FullSHA string `json:"full_sha"`};must(json.Unmarshal(p,&meta))
 if len(meta.Rows)!=246{t.Fatal("actual external selection count")}
 for k,v:=range meta.Files{p,e:=os.ReadFile(filepath.Join(dir,"zarr",k));must(e);if sha(p)!=v{t.Fatal("real producer source identity",k)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.ArrayImportDir(t.Context(),filepath.Join(dir,"zarr"),"","");must(e)
 full,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","",false);must(e);if sha(full)!=meta.FullSHA{t.Fatal("actual full source")}
 for _,lane:=range []string{"tiny","localized","random","sequential"}{
  for rep:=0;rep<3;rep++{for j:=0;j<3;j++{arm:=(rep+j)%3;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now()
   f,e:=s.arrayOpen(root.Tree,root.Generation);must(e);if arm>0{f.dec=&arrayDecoded{m:map[string][]byte{}}};a,e:=f.array("air");must(e)
   if a.chain.ab.shard!=nil{t.Fatal("actual unsharded fixture")}
   var allCalls,allActual,reported int64;var decodes,rows int
   for _,q:=range meta.Rows{if q.Lane!=lane{continue};sel,e:=parseArraySel(q.Region,a.shape,true);must(e);b,st,calls,actual,e:=readSelMeter2346(f,a,sel,arm==2);must(e);if len(b)!=q.Bytes||sha(b)!=q.SHA{t.Fatal("independent exact result",lane,q.Region)}
    allCalls+=calls;allActual+=actual;reported+=st.Bytes;decodes+=st.Chunks;rows++
   }
   f.close();wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("lane=%s arm=%d rep=%d rows=%d actual_source_calls=%d actual_source_bytes=%d reported_decode_input=%d chunks_decoded=%d alloc=%d wall=%s",lane,arm,rep,rows,allCalls,allActual,reported,decodes,after.TotalAlloc-before.TotalAlloc,wall)
  }}
 }
 // One exact immutable source reader remains tied to its original generation
 // while ordinary new generation publication occurs on the same array.
 f,e:=s.arrayOpen(root.Tree,root.Generation);must(e);defer f.close();f.dec=&arrayDecoded{m:map[string][]byte{}};a,e:=f.array("air");must(e)
 sel,e:=parseArraySel("0:8,0:5,0:5",a.shape,true);must(e);old,_,_,_,e:=readSelMeter2346(f,a,sel,true);must(e)
 donor,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","64:72,0:5,0:5",false);must(e);if bytes.Equal(old,donor){t.Fatal("distinct real source region")}
 next,e:=s.ArrayChange(t.Context(),ArrayChange{Tree:root.Tree,Path:"air",Expect:root.Generation,Keep:2,Write:&ArrayWrite{Region:"0:8,0:5,0:5",Data:donor}});must(e);if next.Generation<=root.Generation{t.Fatal("no new generation")}
 still,_,_,_,e:=readSelMeter2346(f,a,sel,true);must(e);if !bytes.Equal(still,old){t.Fatal("immutable old reader output")}
 now,_,e:=s.ArrayRead(root.Tree,next.Generation,"air","0:8,0:5,0:5",false);must(e);if !bytes.Equal(now,donor){t.Fatal("new exact generation")}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
