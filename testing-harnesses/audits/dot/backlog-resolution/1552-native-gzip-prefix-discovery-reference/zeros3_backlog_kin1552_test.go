package main

import("bytes";"compress/gzip";"crypto/sha256";"debug/elf";"fmt";"io";"math";"encoding/json";"math/rand/v2";"os";"path/filepath";"runtime";"slices";"sort";"testing";"time")
type kcase1552 struct{name,family string;raw,logical []byte;man manifestV1;rawK,logicalK kinSketch;rawA,logicalA,tokenA []uint64}
type kmem1552 map[[32]byte][]byte
func (m kmem1552)Size(id [32]byte)(int64,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return int64(len(b)),nil}
func (m kmem1552)ReadAt(id [32]byte,p []byte,off int64)(int,error){b,ok:=m[id];if !ok{return 0,os.ErrNotExist};return bytes.NewReader(b).ReadAt(p,off)}
func gz1552(t *testing.T,p []byte,level int)[]byte{var z bytes.Buffer;g,e:=gzip.NewWriterLevel(&z,level);if e!=nil{t.Fatal(e)};if _,e=g.Write(p);e!=nil{t.Fatal(e)};if e=g.Close();e!=nil{t.Fatal(e)};return z.Bytes()}
func score1552(a,b kinSketch)int64{var score int64;j:=newKinJoin([]kinSketch{a});j.cover(b,func(_ int32,n int64){score=n});return score}
func sketchVotes1552(a,b []uint64)int64{n:=int64(0);for _,v:=range a{if slices.Contains(b,v){n++}};return n}
func controlled1552(t *testing.T)[]kcase1552{
 var rows []kcase1552
 add:=func(name,family string,p []byte){for _,l:=range []int{1,6}{z:=gz1552(t,p,l);if len(z)<kinMin{t.Fatal("short real compressed",name,len(z))};rows=append(rows,kcase1552{name:fmt.Sprintf("%s-l%d",name,l),family:family,raw:z,logical:p})}}
 for _,v:=range []int{179,183,187,191,195}{b,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",v));if e!=nil||len(b)<1<<20{t.Fatal("pinned source",v,e)};at:=(len(b)-(1<<20))/3;add(fmt.Sprintf("source-%d",v),"owner-source",b[at:at+(1<<20)])}
 root:=runtime.GOROOT();for _,name:=range []string{"go","gofmt","compile"}{p:=filepath.Join(root,"bin",name);if name=="compile"{p=filepath.Join(root,"pkg","tool","linux_amd64",name)};f,e:=elf.Open(p);if e!=nil{t.Fatal(e)};b,e:=f.Section(".text").Data();f.Close();if e!=nil||len(b)<512<<10{t.Fatal(e,len(b))};add(name,"elf-"+name,b[:512<<10])}
 // Real differing source/binary families, deterministic interleaving rather than chronology or filename clues.
 r:=rand.New(rand.NewPCG(1550,195));r.Shuffle(len(rows),func(i,j int){rows[i],rows[j]=rows[j],rows[i]})
return rows
}

func TestBacklogKinPrefix1552(t *testing.T){
 rows:=controlled1552(t)
 type priceRow struct{Target,Basis string;Raw,Price int64}
 type idRow struct{Name string;RawSHA string `json:"raw_sha"`;LogicalSHA string `json:"logical_sha"`}
 var oracle struct{Prices []priceRow;Identities []idRow};b,e:=os.ReadFile("oracle-1550.json");if e!=nil||json.Unmarshal(b,&oracle)!=nil{t.Fatal("oracle receipt",e)}
 pric:=map[[2]string]int64{};rawCost:=map[string]int64{};for _,r:=range oracle.Prices{pric[[2]string{r.Target,r.Basis}]=r.Price;rawCost[r.Target]=r.Raw}
 ids:=map[string]idRow{};for _,r:=range oracle.Identities{ids[r.Name]=r};for _,x:=range rows{a:=ids[x.name];if fmt.Sprintf("%x",sha256.Sum256(x.raw))!=a.RawSHA||fmt.Sprintf("%x",sha256.Sum256(x.logical))!=a.LogicalSHA{t.Fatal("exact oracle fixture",x.name)}}
 p:=rsDefaultParams()
 for _,capBytes:=range []int{64<<10,128<<10,256<<10,512<<10,0}{
  var totalNS,allocated int64;sk:=make([]kinSketch,len(rows))
  for i,r:=range rows{runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);st:=time.Now()
    g,e:=gzip.NewReader(bytes.NewReader(r.raw));if e!=nil{t.Fatal(e)};var plain []byte;if capBytes==0{plain,e=io.ReadAll(g)}else{plain,e=io.ReadAll(io.LimitReader(g,int64(capBytes)))};g.Close();if e!=nil||!bytes.Equal(plain,r.logical[:len(plain)]){t.Fatal("exact prefix fixture",r.name,e)}
    f,l:=p.features(plain);sk[i]=newKinSketch(sha256.Sum256(r.raw),f,l);totalNS+=time.Since(st).Nanoseconds();runtime.ReadMemStats(&after);allocated+=int64(after.TotalAlloc-before.TotalAlloc)
  }
  var total,raw,callCount,improved,oracleMatches int64
  for i,r:=range rows{if i==0{continue};type cand struct{j int;score int64;distance float64};var cs []cand;var best int64
    for j,x:=range rows[:i]{v:=score1552(sk[i],sk[j]);best=max(best,v);cs=append(cs,cand{j,v,math.Abs(math.Log(float64(len(r.raw))*float64(len(x.logical))/(float64(len(r.logical))*float64(len(x.raw)))))})}
    sort.SliceStable(cs,func(a,b int)bool{aa,bb:=cs[a].score>=max(1,best/2),cs[b].score>=max(1,best/2);if aa!=bb{return aa};if cs[a].distance!=cs[b].distance{return cs[a].distance<cs[b].distance};return cs[a].score>cs[b].score})
    var chosen []int;add:=func(j int){if len(chosen)<2&&!slices.Contains(chosen,j){chosen=append(chosen,j)}};for _,c:=range cs{if c.score>=max(1,best/2){add(c.j)}};add(0);add(i-1)
    rc:=rawCost[r.name];want:=rc;for _,x:=range rows[:i]{v,ok:=pric[[2]string{r.name,x.name}];if !ok{t.Fatal("oracle complete coverage")};want=min(want,v)}
    got:=rc;for _,j:=range chosen{got=min(got,pric[[2]string{r.name,rows[j].name}])}
    total+=got;raw+=rc;callCount+=int64(len(chosen));if got<rc{improved++};if got==want{oracleMatches++}
    t.Logf("prefix1552 cap=%d target=%s selected=%v price=%d oracle=%d",capBytes,r.name,chosen,got,want)
  }
  t.Logf("prefix1552 aggregate cap=%d raw=%d chosen=%d calls=%d improved=%d oracle_matches=%d ns=%d alloc=%d",capBytes,raw,total,callCount,improved,oracleMatches,totalNS,allocated)
 }
}
