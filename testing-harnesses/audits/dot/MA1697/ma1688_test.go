package main

import(
 "errors"
 "fmt"
 "io/fs"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

func TestMA1688SortedDryMetadataWalk(t *testing.T){
 root:=t.TempDir()
 d:=filepath.Join(root,"tree")
 mustOK(t,os.MkdirAll(filepath.Join(d,"a","a"),0700))
 mustOK(t,os.MkdirAll(filepath.Join(d,"b"),0700))
 for i,p:=range []string{"tree/z","tree/a/z","tree/a/a/a","tree/b/x","file-root"}{
  mustOK(t,os.WriteFile(filepath.Join(root,p),make([]byte,i+1),0600))
 }
 mustOK(t,os.Symlink(filepath.Join(d,"a"),filepath.Join(d,"b","link-directory")))
 mustOK(t,os.Symlink(filepath.Join(d,"a","z"),filepath.Join(root,"link-root")))
 mustOK(t,os.Symlink(filepath.Join(d,"missing-target"),filepath.Join(d,"broken-link")))
 gather:=func(root string,walk func(string,fs.WalkDirFunc)error)([]string,string){
  var got []string
  err:=walk(root,func(path string,e fs.DirEntry,err error)error{
   if err!=nil{
    got=append(got,fmt.Sprintf("walk-error %s %t",path,errors.Is(err,fs.ErrNotExist)))
    if os.IsNotExist(err){return nil}
    return err
   }
   if e.IsDir(){got=append(got,"dir "+path);return nil}
   i,err:=e.Info()
   if err!=nil{return err}
   got=append(got,fmt.Sprintf("file %q %d %v",e.Name(),i.Size(),i.Mode()))
   return nil
  })
  msg:=""
  if err!=nil{msg=err.Error()}
  return got,msg
 }
 for _,path:=range []string{"tree","file-root","link-root","missing-root"}{
  p:=filepath.Join(root,path)
  want,we:=gather(p,filepath.WalkDir)
  got,ge:=gather(p,walkGCDryEntries)
  if we!=ge||!reflect.DeepEqual(want,got){t.Fatalf("%s metadata/order mismatch: %v %q vs %v %q",path,want,we,got,ge)}
 }
}
