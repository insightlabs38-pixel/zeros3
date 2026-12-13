package main
import (
 "archive/tar"
 "compress/gzip"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "syscall"
)
type fileEntry struct{ key string; size int64 }
type changeSet map[string]bool
type pageCost struct{ written, wire, physical, scanned int64 }
func readArchive(path string) ([]fileEntry,error){
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 z,e:=gzip.NewReader(f);if e!=nil{return nil,e};defer z.Close()
 t:=tar.NewReader(z);files:=map[string]int64{}
 for {
  h,e:=t.Next();if e==io.EOF{break};if e!=nil{return nil,e}
  if h.Typeflag!=tar.TypeReg{continue}
  name:=h.Name
  if _,second,ok:=strings.Cut(name,"/");ok {name=second}
  files[name]=h.Size
 }
 rows:=make([]fileEntry,0,len(files))
 for k,n:=range files{rows=append(rows,fileEntry{k,n})}
 slices.SortFunc(rows,func(a,b fileEntry)int{return strings.Compare(a.key,b.key)})
 return rows,nil
}
func rowIdentity(key string,size int64,rev uint64) *objectEntry {
 d:=sha256.Sum256(binary.AppendUvarint(append([]byte(key),0),rev))
 u:=d[:16]
 uuid:=fmt.Sprintf("%x-%x-%x-%x-%x",u[:4],u[4:6],u[6:8],u[8:10],u[10:])
 return &objectEntry{size:size,manifestUUID:uuid,manifestSHA256:d,etag:hex.EncodeToString(d[16:]),contentType:"application/octet-stream"}
}
func writeTree(dir string,rows []fileEntry,changes changeSet,target int,mask byte)(string,pageCost,error){
 var seed [32]byte;seed[31]=1
 stats:=pageCost{}
 tree:=newMetadataTree(seed,func(sum [32]byte,body []byte)error{
  stats.scanned++
  path:=filepath.Join(dir,hex.EncodeToString(sum[:]))
  old,e:=os.Open(path)
  if e==nil{
   b,err:=io.ReadAll(old);old.Close();if err!=nil{return err};if sha256.Sum256(b)!=sum{return fmt.Errorf("page reuse changed bytes")};return nil
  }
  if !os.IsNotExist(e){return e}
  f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
  if _,e=f.Write(body);e==nil{e=f.Sync()}
  if e!=nil{f.Close();return e}
  st,e:=f.Stat();f.Close();if e!=nil{return e}
  stats.written++;stats.wire+=int64(len(body));stats.physical+=st.Sys().(*syscall.Stat_t).Blocks*512
  return nil
 })
 tree.trialLeafTarget,tree.trialMask=target,mask
 for _,r:=range rows{var rev uint64;if changes[r.key]{rev=1};if e:=tree.add([]byte(r.key),rowIdentity(r.key,r.size,rev));e!=nil{return "",stats,e}}
 root,e:=tree.finish()
 return hex.EncodeToString(root.sum[:]),stats,e
}
func main(){
 if len(os.Args)<2{panic("need release .tar.gz paths")}
 emit:=json.NewEncoder(os.Stdout)
 for _,path:=range os.Args[1:]{
  rows,e:=readArchive(path);if e!=nil{panic(e)}
  // Spread edits by content-independent rank, deterministically.
  ordered:=slices.Clone(rows)
  slices.SortFunc(ordered,func(a,b fileEntry)int{
   av,bv:=sha256.Sum256([]byte(a.key)),sha256.Sum256([]byte(b.key))
   return strings.Compare(string(av[:]),string(bv[:]))
  })
  edits:=changeSet{};for _,x:=range ordered[:max(1,len(rows)/100)]{edits[x.key]=true}
  for _,p:=range []struct{name string; target int;mask byte}{{"stock",0,0},{"tuned-to-stock",4096,15},{"small",2048,7}}{
   dir,e:=os.MkdirTemp("","zs3-pages-");if e!=nil{panic(e)}
   func(){defer os.RemoveAll(dir)
    old,first,e:=writeTree(dir,rows,nil,p.target,p.mask);if e!=nil{panic(e)}
    new,second,e:=writeTree(dir,rows,edits,p.target,p.mask);if e!=nil{panic(e)}
    if e:=emit.Encode(map[string]any{"corpus":filepath.Base(path),"policy":p.name,"rows":len(rows),"edits":len(edits),
      "stock_root":old,"edited_root":new,"first_pages":first.written,"first_encoded":first.wire,"first_allocated":first.physical,
      "rewrite_pages":second.written,"rewrite_encoded":second.wire,"rewrite_allocated":second.physical,"scan_pages":second.scanned});e!=nil{panic(e)}
   }()
  }
 }
}
