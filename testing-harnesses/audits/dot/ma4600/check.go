package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestMA4600InventoryBoundVerification(t *testing.T){
 root:=t.TempDir()
 tree:=filepath.Join(root,backupImageDir)
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 must(os.Mkdir(tree,0700))
 data:=[]byte("ZeroS3 verified local artifact\n")
 must(os.WriteFile(filepath.Join(tree,"file"),data,0600))
 inv:=[]byte(fmt.Sprintf("%s%x %d file\n",backupInventoryHeader,sha256.Sum256(data),len(data)))
 must(os.WriteFile(filepath.Join(root,backupInventoryName),inv,0600))
 good:=fmt.Sprintf("%x",sha256.Sum256(inv))
 callbacks:=0
 record:=func(l backupInventoryLine){callbacks++}
 must(checkBackupImage(root,good,int64(len(inv)),record))
 must(checkBackupImage(root,good,-1,record))
 if callbacks!=2{t.Fatal("file proof callback coverage",callbacks)}
 wrong:=fmt.Sprintf("%x",sha256.Sum256([]byte("a different expected inventory")))
 for _,c:=range []struct{sha string;size int64}{{wrong,int64(len(inv))},{good,int64(len(inv))+1}}{
  e:=checkBackupImage(root,c.sha,c.size,nil)
  if e==nil||!strings.Contains(e.Error(),"inventory used to verify files"){t.Fatal("expected identity was not enforced",e)}
 }
}
