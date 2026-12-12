package main
import (
 "bytes"
 "encoding/hex"
 "errors"
 "os"
 "path/filepath"
 "slices"
 "testing"
)
func TestMA2451SharedSnapshotPageNoOverwrite(t *testing.T){
 s,d,w:=ma2449Fixture(t,4639)
 for j:=range d{
  base,e:=s.ma2451StockSnapshotPages(d[j],w[j]);mustOK(t,e)
  got,e:=s.buildSnapshotPages(d[j],w[j]);mustOK(t,e)
  if !bytes.Equal(got,base){t.Fatal("representation changed")}
  back,raw,e:=s.decodeStoredSnapshot(got,nil);mustOK(t,e)
  if !slices.Equal(back.Entries,d[j].Entries)||!bytes.Equal(raw,w[j]){t.Fatal("decoded snapshot bytes drift")}
 }
 raw,e:=s.buildSnapshotPages(d[0],w[0]);mustOK(t,e)
 index,e:=decodeSnapshotPageIndex(raw);mustOK(t,e)
 path:=filepath.Join(s.root,snapshotPagesDir,hex.EncodeToString(index.root[:]))
 good,e:=os.ReadFile(path);mustOK(t,e)
 for _,bad:=range [][]byte{good[:len(good)-1],append(bytes.Clone(good),'!'),bytes.Repeat([]byte{'A'},len(good))}{
  mustOK(t,os.WriteFile(path,bad,0600))
  _,e=s.buildSnapshotPages(d[0],w[0])
  if !errors.Is(e,errSnapshotCorrupt){t.Fatalf("wrong mismatch outcome: %v",e)}
  got,e:=os.ReadFile(path);mustOK(t,e)
  if !bytes.Equal(got,bad){t.Fatal("overwrite of unexpected snapshot page")}
 }
 mustOK(t,os.WriteFile(path,good,0600))
 got,e:=s.buildSnapshotPages(d[0],w[0]);mustOK(t,e)
 if !bytes.Equal(got,raw){t.Fatal("exact prior page no longer usable")}
}
