package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
 "errors"
)
type arrayMeter2359 struct{ arraySrc; calls,actual int64 }
func (m *arrayMeter2359) readAt(off,n int64)([]byte,error){b,e:=m.arraySrc.readAt(off,n);m.calls++;m.actual+=int64(len(b));return b,e}
func readSelMeter2359(f *arrayFiles,a *arrayNode,s arraySel,after bool)(out []byte,st ArrayReadStats,calls,actual int64,err error){
 st=ArrayReadStats{Shape:s.count,Region:s.String(),dec:f.dec,decFixed:f.dec!=nil&&f.rd!=nil&&f.dec.owner==f.rd&&f.over==nil}
 n:=arrayProd(s.count)*int64(a.dtype.size);if n>arrayMaxRead{return nil,st,0,0,arrayErr("selection too large")}
 out=arrayFillOf(a.fill,arrayProd(s.count))
 err=a.cellsOf(s,func(c []int64)error{src,e:=f.open(a.fileOf(c));if e!=nil||src==nil{st.Missing++;return e};st.Cells++;m:=&arrayMeter2359{arraySrc:src};origin:=make([]int64,len(c));for i:=range c{origin[i]=c[i]*a.chunk[i]}
  if st.decFixed!=after{panic("fixed cache binding")};e=a.gather(m,a.chain,a.chunk,origin,s,out,&st);calls+=m.calls;actual+=m.actual;return e})
 st.Out=int64(len(out));return
}
func TestBacklogActualImmutableArrayCache2359(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}};sha:=func(p []byte)string{return fmt.Sprintf("%x",sha256.Sum256(p))}
 dir:="/tmp/zs-resume/studies/2346";p,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));must(e)
 var meta struct{Files map[string]string;Rows []struct{Lane,Region,SHA string;Bytes int};FullSHA string `json:"full_sha"`};must(json.Unmarshal(p,&meta))
 if len(meta.Rows)!=246{t.Fatal("actual external selection count")}
 for k,v:=range meta.Files{p,e:=os.ReadFile(filepath.Join(dir,"zarr",k));must(e);if sha(p)!=v{t.Fatal("real producer source identity",k)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();root,e:=s.ArrayImportDir(t.Context(),filepath.Join(dir,"zarr"),"","");must(e)
 full,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","",false);must(e);if sha(full)!=meta.FullSHA{t.Fatal("actual full source")}
 for _,lane:=range []string{"tiny","localized","random","sequential"}{
  for rep:=0;rep<3;rep++{for j:=0;j<3;j++{arm:=(rep+j)%3;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now()
   f,e:=s.arrayOpen(root.Tree,root.Generation);must(e);if arm>0{f.dec=&arrayDecoded{m:map[string][]byte{}};if arm==2{f.dec.owner=f.rd}};a,e:=f.array("air");must(e)
   if a.chain.ab.shard!=nil{t.Fatal("actual unsharded fixture")}
   var allCalls,allActual,reported int64;var decodes,rows int
   for _,q:=range meta.Rows{if q.Lane!=lane{continue};sel,e:=parseArraySel(q.Region,a.shape,true);must(e);b,st,calls,actual,e:=readSelMeter2359(f,a,sel,arm==2);must(e);if len(b)!=q.Bytes||sha(b)!=q.SHA{t.Fatal("independent exact result",lane,q.Region)}
    allCalls+=calls;allActual+=actual;reported+=st.Bytes;decodes+=st.Chunks;rows++
   }
   f.close();wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("lane=%s arm=%d rep=%d rows=%d actual_source_calls=%d actual_source_bytes=%d reported_decode_input=%d chunks_decoded=%d alloc=%d wall=%s",lane,arm,rep,rows,allCalls,allActual,reported,decodes,after.TotalAlloc-before.TotalAlloc,wall)
  }}
 }
 // One exact immutable source reader remains tied to its original generation
 // while ordinary new generation publication occurs on the same array.
 f,e:=s.arrayOpen(root.Tree,root.Generation);must(e);defer f.close();f.dec=&arrayDecoded{owner:f.rd,m:map[string][]byte{}};a,e:=f.array("air");must(e)
 sel,e:=parseArraySel("0:8,0:5,0:5",a.shape,true);must(e);old,_,_,_,e:=readSelMeter2359(f,a,sel,true);must(e)
 donor,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","64:72,0:5,0:5",false);must(e);if bytes.Equal(old,donor){t.Fatal("distinct real source region")}
 next,e:=s.ArrayChange(t.Context(),ArrayChange{Tree:root.Tree,Path:"air",Expect:root.Generation,Keep:2,Write:&ArrayWrite{Region:"0:8,0:5,0:5",Data:donor}});must(e);if next.Generation<=root.Generation{t.Fatal("no new generation")}
 still,_,_,_,e:=readSelMeter2359(f,a,sel,true);must(e);if !bytes.Equal(still,old){t.Fatal("immutable old reader output")}
 now,_,e:=s.ArrayRead(root.Tree,next.Generation,"air","0:8,0:5,0:5",false);must(e);if !bytes.Equal(now,donor){t.Fatal("new exact generation")}
 // Native layout change exercises the production source-cache creation, not just the meter.
 l,e:=s.ArrayChange(t.Context(),ArrayChange{Tree:root.Tree,Path:"air",Expect:next.Generation,Keep:3,Layout:&ArrayLayout{Chunks:[]int64{8,25,53}}});must(e)
 got,_,e:=s.ArrayRead(root.Tree,l.Generation,"air","0:8,0:5,0:5",false);must(e);if !bytes.Equal(got,donor){t.Fatal("native relayout selected data")}
 before,_,e:=s.ArrayRead(root.Tree,next.Generation,"air","",false);must(e)
 after,_,e:=s.ArrayRead(root.Tree,l.Generation,"air","",false);must(e);if !bytes.Equal(before,after){t.Fatal("native exact entire relayout")}
 oldFull,_,e:=s.ArrayRead(root.Tree,root.Generation,"air","",false);must(e);if sha(oldFull)!=meta.FullSHA{t.Fatal("old full source")}
 // Unbound/mutable caches retain the original underlying read failure behavior.
 bad:=arrayError2359{};probe:=ArrayReadStats{dec:&arrayDecoded{m:map[string][]byte{fmt.Sprint(a.path,[]int64{0,0,0}):{1}}}}
 if e=a.gather(bad,a.chain,a.chunk,[]int64{0,0,0},sel,nil,&probe);!errors.Is(e,errArrayProbe2359){t.Fatal("unbound read error",e)}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}

var errArrayProbe2359=errors.New("private read failure")
type arrayError2359 struct{}
func(arrayError2359)size()int64{return 1}
func(arrayError2359)readAt(off,n int64)([]byte,error){return nil,errArrayProbe2359}
