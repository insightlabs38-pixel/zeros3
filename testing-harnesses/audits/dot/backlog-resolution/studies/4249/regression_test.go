package main
import("bufio";"bytes";"crypto/sha256";"encoding/binary";"fmt";"math/rand";"os";"path/filepath";"runtime";"sort";"testing";"time")
type backup4249MPH struct{g []uint32; offsets []int; part int; salt uint64}
func backup4249Vertices(salt uint64,p []byte,part int)[3]int{
 var buf [4104]byte;binary.LittleEndian.PutUint64(buf[:8],salt);n:=copy(buf[8:],p);h:=sha256.Sum256(buf[:8+n])
 return [3]int{int(binary.LittleEndian.Uint64(h[:8])%uint64(part)),part+int(binary.LittleEndian.Uint64(h[8:16])%uint64(part)),2*part+int(binary.LittleEndian.Uint64(h[16:24])%uint64(part))}
}
func buildBackup4249MPH(rows []backupInventoryLine,offsets []int)(backup4249MPH,bool){
 n:=len(rows);if n==0{return backup4249MPH{},false};part:=(n*13+29)/30+1;size:=3*part
 type peel struct{edge,pivot int}
 for salt:=uint64(1);salt<=64;salt++{
  deg:=make([]int,size);xor:=make([]int,size);edges:=make([][3]int,n)
  for i,r:=range rows{v:=backup4249Vertices(salt,[]byte(r.path),part);edges[i]=v;for _,x:=range v{deg[x]++;xor[x]^=i}}
  q:=make([]int,0,size);for i,d:=range deg{if d==1{q=append(q,i)}}
  order:=make([]peel,0,n)
  for j:=0;j<len(q);j++{p:=q[j];if deg[p]!=1{continue};edge:=xor[p];order=append(order,peel{edge,p});for _,v:=range edges[edge]{deg[v]--;xor[v]^=edge;if deg[v]==1{q=append(q,v)}}}
  if len(order)!=n{continue}
  g:=make([]uint32,size)
  for j:=n-1;j>=0;j--{e:=order[j];sum:=0;for _,v:=range edges[e.edge]{if v!=e.pivot{sum+=int(g[v])}};g[e.pivot]=uint32((e.edge+n-sum%n)%n)}
  mph:=backup4249MPH{g,append([]int(nil),offsets...),part,salt}
  for j,r:=range rows{if mph.ordinal([]byte(r.path))!=j{return backup4249MPH{},false}}
  return mph,true
 }
 return backup4249MPH{},false
}
func(m backup4249MPH) ordinal(p []byte)int{v:=backup4249Vertices(m.salt,p,m.part);return int((uint64(m.g[v[0]])+uint64(m.g[v[1]])+uint64(m.g[v[2]]))%uint64(len(m.offsets)))}
func TestBacklogNativeBackupInventorySeek4249(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 eng,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(eng))!="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"{t.Fatal("owner source")}
 for _,objects:=range []int{128,2048}{t.Run(fmt.Sprintf("objects-%d",objects),func(t *testing.T){
  store:=t.TempDir();s,e:=OpenStore(store);must(e);must(s.CreateBucket("inventory"))
  for i:=0;i<objects;i++{start:=i*4013;if start+4096>len(eng){t.Fatal("source range")};_,e=s.PutObject("inventory",fmt.Sprintf("source-%06d",i),eng[start:start+4096],"application/octet-stream",nil);must(e)}
  check,e:=s.Verify(true);must(e);if !check.OK(){t.Fatal(check.Issues)};s.sealSegments();must(s.Close())
  artifact:=t.TempDir();inv:=filepath.Join(artifact,backupInventoryName);f,e:=os.Create(inv);must(e);bw:=bufio.NewWriterSize(f,256<<10);_,e=bw.WriteString(backupInventoryHeader);must(e)
  capture,e:=captureStore(store,filepath.Join(artifact,backupImageDir),bw,nil,nil);must(e);must(bw.Flush());must(f.Sync());must(f.Close())
  var records []backupInventoryLine;hash,size,e:=readBackupInventory(inv,func(q backupInventoryLine)error{records=append(records,q);return nil});must(e);must(checkBackupImage(artifact,fmt.Sprintf("%x",hash),size,nil))
  raw,e:=os.ReadFile(inv);must(e);if int64(len(raw))!=size||sha256.Sum256(raw)!=hash{t.Fatal("owned inventory proof")}
  hlen:=len(backupInventoryHeader);end:=len(raw);all:=make([]int,0,len(records));off:=hlen
  line:=func(at int)([]byte,int){if at<0||at>=len(raw){t.Fatal("row offset")};n:=bytes.IndexByte(raw[at:],'\n');if n<0{t.Fatal("row termination")};return raw[at:at+n],at+n+1}
  path:=func(row []byte)[]byte{_,rest,ok:=bytes.Cut(row,[]byte(" "));if !ok{t.Fatal("first cut")};_,p,ok:=bytes.Cut(rest,[]byte(" "));if !ok{t.Fatal("second cut")};return p}
  for i,q:=range records{all=append(all,off);r,next:=line(off);if string(path(r))!=q.path{t.Fatal("path exact",i)};off=next};if off!=end{t.Fatal("inventory extent")}
  type query struct{path []byte;found bool;value []byte}
  ref:=map[string]int{};for i,q:=range records{ref[q.path]=all[i]}
  var queries []query;rng:=rand.New(rand.NewSource(4249))
  for i:=0;i<256;i++{j:=rng.Intn(len(records));p:=records[j].path;if i%4==0{p+=".missing-4249"};q:=query{path:[]byte(p)};if a,ok:=ref[p];ok{q.found=true;q.value,_=line(a)};queries=append(queries,q)}
  // Include exact first/last, missing predecessor/successor and a directory.
  for _,p:=range []string{records[0].path,records[len(records)-1].path,"!missing","zzzzzzzzzz","chunks"}{q:=query{path:[]byte(p)};if a,ok:=ref[p];ok{q.found=true;q.value,_=line(a)};queries=append(queries,q)}
  type meter struct{Read,Probe int64}
  for _,stride:=range []int{0,1,32,128,512}{
   var fences []int
   before:=time.Now();if stride>0{for at,i:=hlen,0;at<end;i++{if i%stride==0{fences=append(fences,at)};_,next:=line(at);at=next}};build:=time.Since(before).Nanoseconds()
   lookup:=func(q query,m *meter)([]byte,bool){
    cmp:=func(at int)int{r,_:=line(at);m.Read+=int64(len(r)+1);m.Probe++;return inventoryPathCompare(path(r),q.path)}
    start,stop:=hlen,end
    if stride>0{j:=sort.Search(len(fences),func(i int)bool{return cmp(fences[i])>0})-1;if j<0{return nil,false};start=fences[j];if j+1<len(fences){stop=fences[j+1]}}
    for a:=start;a<stop;{r,next:=line(a);m.Read+=int64(len(r)+1);m.Probe++;c:=inventoryPathCompare(path(r),q.path);if c==0{return r,true};if c>0{return nil,false};a=next};return nil,false
   }
   var m meter;var a,b runtime.MemStats;runtime.ReadMemStats(&a);started:=time.Now()
   for j:=0;j<3;j++{for _,q:=range queries{got,ok:=lookup(q,&m);if ok!=q.found||ok&&!bytes.Equal(got,q.value){t.Fatal("exact query",stride,string(q.path))}}};elapsed:=time.Since(started).Nanoseconds();runtime.ReadMemStats(&b)
   t.Logf("actual inventory objects=%d files=%d rows=%d invBytes=%d stride=%d offsets=%d offsetBacking=%d buildNS=%d queries=%d logicalProbeBytes=%d comparisons=%d allocation=%d wallNS=%d",objects,capture.Files,len(records),size,stride,len(fences),cap(fences)*8,build,3*len(queries),m.Read,m.Probe,b.TotalAlloc-a.TotalAlloc,elapsed)
  }
  before:=time.Now();mph,ok:=buildBackup4249MPH(records,all);build:=time.Since(before).Nanoseconds();if !ok{t.Fatal("bounded MPHF construction")}
  var meterBytes int64;var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
  for j:=0;j<3;j++{for _,q:=range queries{
   ordinal:=mph.ordinal(q.path);r,_:=line(mph.offsets[ordinal]);meterBytes+=int64(len(r)+1);found:=bytes.Equal(path(r),q.path)
   if found!=q.found||found&&!bytes.Equal(r,q.value){t.Fatal("MPHF exact membership")}
  }}
  elapsed:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
  t.Logf("actual inventory MPH objects=%d rows=%d invBytes=%d vertexSlots=%d sideBacking=%d salt=%d buildNS=%d queries=%d logicalProbeBytes=%d allocation=%d wallNS=%d",objects,len(records),size,len(mph.g),cap(mph.g)*4+cap(mph.offsets)*8,mph.salt,build,3*len(queries),meterBytes,b.TotalAlloc-a.TotalAlloc,elapsed)
 }) }
}
