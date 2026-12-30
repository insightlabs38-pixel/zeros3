package main
import("bytes";"compress/flate";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"sort";"strings";"testing")
type pg4811Rec struct{mode int;payload []byte;base [32]byte}
type pg4811Stage struct{Stage string; Files []struct{File,SourceSHA string}}
func TestPostgresAnchorResidual4812(t *testing.T){
 var m []pg4811Stage;p,e:=os.ReadFile("/tmp/zs-resume/studies/4792/out/source.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)}
 for _,variant:=range []string{"subtract","dict","best","subtract-anchor","dict-anchor","best-anchor"}{
 db:=map[[32]byte]pg4811Rec{};prev:=map[string]map[int][32]byte{};anchors:=map[string]map[int][32]byte{};total,metadata,cold:=0,0,0
 var get func([32]byte)[]byte
 get=func(h [32]byte)[]byte{r:=db[h];if r.mode==0{return r.payload};var base []byte;if r.mode>=2{base=get(r.base)};var rd io.ReadCloser;if r.mode==4{rd=flate.NewReaderDict(bytes.NewReader(r.payload),base)}else{rd=flate.NewReader(bytes.NewReader(r.payload))};x,e:=io.ReadAll(rd);rd.Close();if e!=nil{t.Fatal(e)};if r.mode==2{for i:=range x{x[i]^=base[i]}}else if r.mode==3{for i:=range x{x[i]+=base[i]}};if sha256.Sum256(x)!=h{t.Fatal("decoded identity")};return x}
 var price func([32]byte)int;price=func(h [32]byte)int{r:=db[h];n:=37+len(r.payload);if r.mode>=2{n+=32+price(r.base)};return n}
 for _,a:=range m{now:=map[string]map[int][32]byte{};files:=append([]struct{File,SourceSHA string}(nil),a.Files...);sort.Slice(files,func(i,j int)bool{return files[i].File<files[j].File});record,delta,reused:=0,[5]int{},0
 for _,f:=range files{if filepath.Ext(f.File)!=".bin"{continue};p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4792_ROOT"),a.Stage,f.File));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=f.SourceSHA{t.Fatal("source")};now[f.File]=map[int][32]byte{};if anchors[f.File]==nil{anchors[f.File]=map[int][32]byte{}};var recon []byte
 for i:=0;i<len(p);i+=8192{b:=p[i:min(i+8192,len(p))];id:=sha256.Sum256(b);now[f.File][i]=id;metadata+=32;if _,ok:=db[id];ok{reused++}else{r:=pg4811Rec{payload:b};z:=xdDeflate(b,6);if len(z)<len(b){r=pg4811Rec{mode:1,payload:z}};incumbent:=len(r.payload);lookup:=prev[f.File];if strings.HasSuffix(variant,"-anchor"){lookup=anchors[f.File]};if pid,ok:=lookup[i];ok&&db[pid].mode<2{base:=get(pid);if len(base)==len(b){offer:=func(mode int,p []byte){save:=incumbent-len(p)-32;if save>=64&&save*100>=15*(37+incumbent)&&(r.mode<2||len(p)<len(r.payload)){r=pg4811Rec{mode:mode,payload:p,base:pid}}};if strings.HasPrefix(variant,"best"){x:=make([]byte,len(b));for i:=range x{x[i]=b[i]^base[i]};offer(2,xdDeflate(x,6))};if strings.HasPrefix(variant,"subtract")||strings.HasPrefix(variant,"best"){offer(3,xdDeflate(xdResidual(b,base),6))};if strings.HasPrefix(variant,"dict")||strings.HasPrefix(variant,"best"){offer(4,xdDeflateDict(b,base))}}};db[id]=r;record+=37+len(r.payload);if r.mode>=2{record+=32;delta[r.mode]++}};if db[id].mode<2{anchors[f.File][i]=id};q:=get(id);if !bytes.Equal(q,b){t.Fatal("page replay")};recon=append(recon,q...);if i/8192%7==0{cold+=price(id)}};if !bytes.Equal(recon,p){t.Fatal("file replay")}}
 prev=now;total+=record;t.Logf("variant=%s stage=%s record=%d reused=%d xor/sub/dict=%d/%d/%d",variant,a.Stage,record,reused,delta[2],delta[3],delta[4])}
 t.Logf("variant=%s total record=%d manifest=%d selected cold encoded input=%d",variant,total,metadata,cold)}
}
