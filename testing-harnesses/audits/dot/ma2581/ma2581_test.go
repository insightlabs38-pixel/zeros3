package main
import ("bytes";"errors";"os";"path/filepath";"testing")
func TestMA2581TransferInputValidDescriptor(t *testing.T){
 dir:=t.TempDir()
 p,q:=filepath.Join(dir,"first"),filepath.Join(dir,"second")
 mustOK(t,os.WriteFile(p,[]byte("original"),0600))
 mustOK(t,os.WriteFile(q,[]byte("other"),0600))
 var in dirSyncInput
 defer in.close()
 f,e:=in.forPath(p);mustOK(t,e)
 again,e:=in.forPath(p);mustOK(t,e)
 if again!=f{t.Fatal("same valid path opened twice")}
 if _,e=in.forPath(filepath.Join(dir,"missing"));!errors.Is(e,os.ErrNotExist){t.Fatal("file error changed",e)}
 if in.file!=nil||in.path!=""{t.Fatal("invalid descriptor retained a cache identity")}
 f,e=in.forPath(p);mustOK(t,e)
 got:=make([]byte,8);_,e=f.ReadAt(got,0);mustOK(t,e)
 if !bytes.Equal(got,[]byte("original")){t.Fatal("transfer descriptor returned incorrect bytes")}
 second,e:=in.forPath(q);mustOK(t,e)
 got=make([]byte,5);_,e=second.ReadAt(got,0);mustOK(t,e)
 if !bytes.Equal(got,[]byte("other")){t.Fatal("path switch returned incorrect bytes")}
}
