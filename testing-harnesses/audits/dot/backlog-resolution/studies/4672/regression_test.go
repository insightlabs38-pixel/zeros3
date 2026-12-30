package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"math/rand";"os";"path/filepath";"strings";"testing")
type zfs4672Count struct{r io.ReaderAt;bytes int64}
func(c *zfs4672Count)ReadAt(p []byte,off int64)(int,error){n,e:=c.r.ReadAt(p,off);c.bytes+=int64(n);return n,e}
func TestZFSSendRedupView4672(t *testing.T){
 var m struct{Rows []struct{File,RecipeSHA string;SourceBytes,ExpandedBytes,RecipeBytes int64;Records int}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4671/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)};ctx:=context.Background()
 for _,q:=range m.Rows{base:=os.Getenv("ZS4662_INPUT");source,e:=os.ReadFile(filepath.Join(base,q.File));if e!=nil{t.Fatal(e)};official,e:=os.ReadFile(filepath.Join(base,strings.TrimSuffix(q.File,".zsend")+".redup"));if e!=nil{t.Fatal(e)};recipe,e:=os.ReadFile(filepath.Join("/tmp/zs-resume/studies/4671/fixtures",q.File+".zrcp"));if e!=nil{t.Fatal(e)};reader:=&zfs4672Count{r:bytes.NewReader(source)}
 view,e:=BuildZFSSendRedupView(ctx,reader,q.SourceBytes,sha256.Sum256(source),q.SourceBytes,1<<20,q.ExpandedBytes,2000,1000);if e!=nil||view.Size()!=q.ExpandedBytes||view.ExpandedSHA()!=sha256.Sum256(official){t.Fatal("view",e)};rec,receipt:=view.Recipe();if int64(len(rec))!=q.RecipeBytes||receipt!=id(q.RecipeSHA)||!bytes.Equal(rec,recipe){t.Fatal("canonical recipe bytes")}
 opened,e:=OpenZFSSendRedupView(ctx,reader,q.SourceBytes,sha256.Sum256(source),receipt,rec,q.SourceBytes,q.ExpandedBytes,2000);if e!=nil{t.Fatal(e)};rng:=rand.New(rand.NewSource(4672));reader.bytes=0;var wanted int64;for i:=0;i<256;i++{off:=rng.Int63n(q.ExpandedBytes);n:=min(int64([]int{32,4096,16384}[i%3]),q.ExpandedBytes-off);p:=make([]byte,n);got,e:=opened.ReadAt(p,off);if e!=nil||int64(got)!=n||!bytes.Equal(p,official[off:off+n]){t.Fatal("selected expanded view",off,e)};wanted+=n};selected:=reader.bytes;full:=make([]byte,q.ExpandedBytes);n,e:=view.ReadAt(full,0);if e!=nil||int64(n)!=q.ExpandedBytes||!bytes.Equal(full,official){t.Fatal("full virtual expanded output")}
 bad:=append([]byte(nil),rec...);bad[100]^=1;if p,e:=OpenZFSSendRedupView(ctx,reader,q.SourceBytes,sha256.Sum256(source),receipt,bad,q.SourceBytes,q.ExpandedBytes,2000);e==nil||p!=nil{t.Fatal("wrong recipe identity")}
 p:=make([]byte,13);n,e=opened.ReadAt(p,q.ExpandedBytes-5);if n!=5||e!=io.EOF||!bytes.Equal(p[:5],official[q.ExpandedBytes-5:]){t.Fatal("ReaderAt tail behavior")};t.Logf("%s original=%d virtual=%d compact recipe=%d selected source=%d selected bytes=%d",q.File,q.SourceBytes,q.ExpandedBytes,len(rec),selected,wanted)
 }
}
