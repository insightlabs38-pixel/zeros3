package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"io";"os";"path/filepath";"strings";"testing")
type zfs4670Short struct{remaining int}
func(w *zfs4670Short)Write(p []byte)(int,error){n:=min(w.remaining,len(p));w.remaining-=n;if n!=len(p){return n,io.ErrShortWrite};return n,nil}
func TestZFSSendRedup4670(t *testing.T){
 var m struct{Rows []struct{File,SourceSHA,ExpandedSHA string;OriginalBytes,ExpandedBytes int64;Records []struct{OriginalOffset,ExpandedOffset,PayloadBytes int64;HeaderSHA,PayloadSHA string}}}
 raw,e:=os.ReadFile("/tmp/zs-resume/studies/4669/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)};id:=func(s string)[32]byte{z,e:=hex.DecodeString(s);if e!=nil||len(z)!=32{t.Fatal("digest")};return [32]byte(z)}
 ctx:=context.Background();var totalOriginal,totalExpanded int64;for _,q:=range m.Rows{base:=os.Getenv("ZS4662_INPUT");source,e:=os.ReadFile(filepath.Join(base,q.File));if e!=nil{t.Fatal(e)};official,e:=os.ReadFile(filepath.Join(base,strings.TrimSuffix(q.File,".zsend")+".redup"));if e!=nil{t.Fatal(e)};var b bytes.Buffer;r,e:=WriteZFSSendRedup(ctx,bytes.NewReader(source),&b,q.OriginalBytes,id(q.SourceSHA),q.OriginalBytes,1<<20,q.ExpandedBytes,2000,1000);if e!=nil||r.SourceSHA!=id(q.SourceSHA)||r.ExpandedSHA!=id(q.ExpandedSHA)||r.ExpandedBytes!=q.ExpandedBytes||r.Records!=len(q.Records)||!bytes.Equal(b.Bytes(),official){t.Fatal(q.File,e)}
 for _,v:=range q.Records{z:=b.Bytes()[v.ExpandedOffset:v.ExpandedOffset+312+v.PayloadBytes];if sha256.Sum256(z[:312])!=id(v.HeaderSHA)||sha256.Sum256(z[312:])!=id(v.PayloadSHA){t.Fatal("exact wire record")}}
 var no bytes.Buffer;if r,e:=WriteZFSSendRedup(ctx,bytes.NewReader(source),&no,q.OriginalBytes,id(q.SourceSHA),q.OriginalBytes,1<<20,q.ExpandedBytes-1,2000,1000);e==nil||r!=(ZFSSendRedupReceipt{})||no.Len()!=0{t.Fatal("preflight output budget")}
 w:=&zfs4670Short{remaining:500};if r,e:=WriteZFSSendRedup(ctx,bytes.NewReader(source),w,q.OriginalBytes,id(q.SourceSHA),q.OriginalBytes,1<<20,q.ExpandedBytes,2000,1000);e==nil||r!=(ZFSSendRedupReceipt{}){t.Fatal("partial writer reported success")};totalOriginal+=q.OriginalBytes;totalExpanded+=q.ExpandedBytes
 };t.Logf("actual plain and raw encrypted official redup exact original=%d expanded=%d, bounded writer and exact source proofs",totalOriginal,totalExpanded)
}
