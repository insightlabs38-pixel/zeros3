package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "syscall"
 "testing"
)

func TestMA1982CaptureCopySharedSparseWorkspace(t *testing.T) {
 work:=os.Getenv("MA1982_EXT4")
 if work==""{work="."}
 dir,err:=os.MkdirTemp(work,"backup-copy-workspace-")
 if err!=nil{t.Fatal(err)}
 defer os.RemoveAll(dir)
 var st syscall.Statfs_t
 if err := syscall.Statfs(dir,&st);err!=nil || st.Type!=0xef53 {
  t.Skipf("requires ext4 test workspace, type=%x err=%v",st.Type,err)
 }
 src,dst,restored:=filepath.Join(dir,"source"),filepath.Join(dir,"image"),filepath.Join(dir,"restored")
 for _,p:=range []string{src,restored}{if err=os.Mkdir(p,0700);err!=nil{t.Fatal(err)}}
 specs:=[]struct{size,off,n int64; cap int}{
  {0,0,0,0},
  {7309017,0,0,0},
  {9000019,8192,3001,4096},
  {19000127,4<<20,4301,8192},
  {int64(2<<20)+311,0,int64(2<<20)+311,1<<20},
  {4119,0,4119,1<<20},
 }
 var inventory, expected bytes.Buffer
 expected.WriteString(backupInventoryHeader)
 inventory.WriteString(backupInventoryHeader)
 for i,s:=range specs {
  name:=fmt.Sprintf("file-%02d",i)
  f,err:=os.OpenFile(filepath.Join(src,name),os.O_CREATE|os.O_RDWR,0600)
  if err!=nil{t.Fatal(err)}
  if err=f.Truncate(s.size);err!=nil{t.Fatal(err)}
  if s.n!=0{
   b:=make([]byte,s.n);for j:=range b{b[j]=byte(173*j+41*i)}
   if _,err=f.WriteAt(b,s.off);err!=nil{t.Fatal(err)}
  }
  if err=f.Sync();err!=nil{t.Fatal(err)}
  h:=sha256.New()
  if _,err=io.Copy(h,f);err!=nil{t.Fatal(err)}
  if err=f.Close();err!=nil{t.Fatal(err)}
  fmt.Fprintf(&expected,"%x %d %s\n",h.Sum(nil),s.size,name)
 }
 cs,err:=captureStore(src,dst,&inventory,nil)
 if err!=nil||!bytes.Equal(inventory.Bytes(),expected.Bytes()){t.Fatalf("capture mismatch: %v",err)}
 inv:=filepath.Join(dir,"INVENTORY")
 if err=os.WriteFile(inv,inventory.Bytes(),0600);err!=nil{t.Fatal(err)}
 var workspace []byte
 var total,allocation int64
 var i int
 gotHash,gotSize,err:=readBackupInventory(inv,func(l backupInventoryLine)error{
  h:=sha256.New()
  to:=filepath.Join(restored,l.path)
  n,err:=copyFileSparse(filepath.Join(dst,l.path),to,h,&workspace)
  if err!=nil{return err}
  if n!=l.size||!bytes.Equal(h.Sum(nil),l.sum[:]){return fmt.Errorf("copy logical digest %s",l.path)}
  if got,want:=cap(workspace),specs[i].cap;got!=want{return fmt.Errorf("workspace cap %d want %d",got,want)}
  for _,d:=range []string{src,dst}{
   if a,b:=allocatedBytes(filepath.Join(d,l.path)),allocatedBytes(to);a!=b{return fmt.Errorf("ext4 blocks %s %d != %d",l.path,a,b)}
  }
  total+=n;allocation+=allocatedBytes(to);i++
  return nil
 })
 if err!=nil{t.Fatal(err)}
 if i!=len(specs)||cs.Files!=int64(i)||cs.Bytes!=total||cs.Allocated!=allocation||gotHash!=sha256.Sum256(inventory.Bytes())||gotSize!=int64(inventory.Len()){
  t.Fatalf("unexpected extent/inventory totals: files %d stats %+v total %d alloc %d",i,cs,total,allocation)
 }
}
