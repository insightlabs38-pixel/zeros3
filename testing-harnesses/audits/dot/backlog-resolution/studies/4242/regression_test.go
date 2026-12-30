package main
import("bytes";"context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"testing")
func TestBacklogNativeLAZChunkTableEncode4242(t *testing.T){
 ctx:=context.Background();must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var refs []struct{Name,SHA string;Actual,Adaptive bool;Count,Bytes int}
 var sources []struct{Source,SourceSHA string;Root int;TableOffset int64;Rows []struct{Points uint64;Bytes int64}}
 read:=func(p string,v any){b,e:=os.ReadFile(p);must(e);must(json.Unmarshal(b,v))}
 read("/tmp/zs-resume/studies/4241/out/result.json",&refs);read("/tmp/zs-resume/studies/4235/out/result.json",&sources)
 if len(refs)!=23||len(sources)!=18{t.Fatal("inventory")}
 roots:=[]string{os.Getenv("ZS4215_INPUT"),os.Getenv("ZS4216_INPUT"),os.Getenv("ZS4219_INPUT")};n:=0
 for i,f:=range refs{
  var raw []byte
  if f.Actual{s:=sources[i];if s.Source!=f.Name{t.Fatal("source order")};b,e:=os.ReadFile(filepath.Join(roots[s.Root],s.Source));must(e);if fmt.Sprintf("%x",sha256.Sum256(b))!=s.SourceSHA{t.Fatal("source")};raw=b[s.TableOffset:s.TableOffset+int64(f.Bytes)]}else{b,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4237_INPUT"),f.Name+".bin"));must(e);raw=b}
  if len(raw)!=f.Bytes||fmt.Sprintf("%x",sha256.Sum256(raw))!=f.SHA{t.Fatal("external wire")}
  rows,e:=decodeLAZChunkTable(ctx,raw,f.Adaptive,f.Count);must(e);if len(rows)!=f.Count{t.Fatal("count")};if f.Actual{for j,r:=range rows{q:=sources[i].Rows[j];if int64(r.Bytes)!=q.Bytes||f.Adaptive&&uint64(r.Points)!=q.Points{t.Fatal("actual geometry")}}}
  b,e:=encodeLAZChunkTable(ctx,rows,f.Adaptive,f.Count,f.Bytes);must(e);if !bytes.Equal(b,raw){t.Fatal("exact wire",f.Name)}
  if b,e:=encodeLAZChunkTable(ctx,rows,f.Adaptive,f.Count,f.Bytes-1);e==nil||b!=nil{t.Fatal("output limit",f.Name)}
  if b,e:=encodeLAZChunkTable(ctx,rows,f.Adaptive,f.Count-1,f.Bytes);e==nil||b!=nil{t.Fatal("count limit")}
  n+=len(rows)
 }
 b,e:=encodeLAZChunkTable(ctx,nil,true,0,8);must(e);if !bytes.Equal(b,make([]byte,8)){t.Fatal("empty")}
 if b,e:=encodeLAZChunkTable(ctx,[]lazTableEntry{{1,2}},false,1,32);e==nil||b!=nil{t.Fatal("fixed nonzero count")}
 cx,cancel:=context.WithCancel(ctx);cancel();if b,e:=encodeLAZChunkTable(cx,nil,true,0,8);e==nil||b!=nil{t.Fatal("cancel")}
 t.Logf("exact arithmetic encoder %d actual/controlled tables %d integer rows",len(refs),n)
}
