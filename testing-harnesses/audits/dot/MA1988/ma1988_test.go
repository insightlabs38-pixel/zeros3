package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestMA1988BackupImageSequentialVerify(t *testing.T){
 t.Parallel()
 for i:=range 2{
  t.Run(fmt.Sprintf("image-%d",i),func(t *testing.T){
   t.Parallel()
   root:=t.TempDir()
   image:=filepath.Join(root,backupImageDir)
   if e:=os.MkdirAll(image,0755);e!=nil{t.Fatal(e)}
   var inv,expected,got bytes.Buffer
   inv.WriteString(backupInventoryHeader)
   for j,n:=range []int{0,1,151,4096,32767,32768,32769,131113,17,0}{
    name:=fmt.Sprintf("record-%02d",j)
    b:=make([]byte,n)
    for k:=range b{b[k]=byte((k*101)^(k>>11)^(i*141+j))}
    if e:=os.WriteFile(filepath.Join(image,name),b,0600);e!=nil{t.Fatal(e)}
    d:=sha256.Sum256(b)
    fmt.Fprintf(&inv,"%x %d %s\n",d,n,name)
    fmt.Fprintf(&expected,"%x %d %s\n",d,n,name)
   }
   if e:=os.WriteFile(filepath.Join(root,backupInventoryName),inv.Bytes(),0600);e!=nil{t.Fatal(e)}
   if e:=checkBackupImage(root,func(l backupInventoryLine){fmt.Fprintf(&got,"%x %d %s\n",l.sum,l.size,l.path)});e!=nil||!bytes.Equal(got.Bytes(),expected.Bytes()){t.Fatalf("exact verification mismatch: %v",e)}
  })
 }
}
