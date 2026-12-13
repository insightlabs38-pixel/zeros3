package main
import("bytes";"crypto/sha256";"net/http";"os";"path/filepath";"testing")
func TestMA2590OversizeSoloTransfer(t *testing.T){
 root:=t.TempDir()
 small:=map[string][]byte{"a-before":genRandomBytes(259001,160000),"c-after":genRandomBytes(259002,210000)}
 writeDirSyncTree(t,root,small)
 f,e:=os.Create(filepath.Join(root,"b-large"));mustOK(t,e)
 h:=sha256.New()
 block:=genRandomBytes(259003,1<<20)
 for range 65{
  n,e:=f.Write(block);mustOK(t,e);if n!=len(block){t.Fatal("short fixture block")}
  h.Write(block)
 }
 mustOK(t,f.Close())
 dst:=newDF86Peer(t,"b")
 got,e:=syncDirectory(root,"b","",dst.cfg());mustOK(t,e)
 if !got.OK()||got.Synced!=3{t.Fatalf("native mixed directory: %+v",got)}
 count:=func(path string)int{return dst.count(http.MethodPost+" "+path)}
 if count(nativeBatchCommit)!=2||count(zeros3SyncCommitPath)!=1{
  t.Fatalf("large object did not use a separate solo commit: batch=%d solo=%d",count(nativeBatchCommit),count(zeros3SyncCommitPath))
 }
 for k,want:=range small{
  _,body,e:=dst.srv.store.GetObject("b",k);mustOK(t,e)
  if !bytes.Equal(body,want){t.Fatalf("changed neighbor %s",k)}
 }
 _,body,e:=dst.srv.store.GetObject("b","b-large");mustOK(t,e)
 sha:=sha256.Sum256(body)
 if len(body)!=65<<20||!bytes.Equal(sha[:],h.Sum(nil)){t.Fatal("large signed object changed")}
}
