package main
import (
 "bytes"
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

func TestMA2446MultipartPagePublication(t *testing.T){
 a,b:=ma2441Store(t),ma2441Store(t)
 for _,n:=range []int{128,1025,8195}{
  refs,size:=ma2441Refs(n)
  want,e:=a.ma2446StockPages(refs,size);mustOK(t,e)
  for range 2{
   got,e:=b.writeJournalPartPages(refs,size);mustOK(t,e)
   if got!=want{t.Fatal("exact page root changed",n)}
   material,e:=b.multipartPageRefs(got,nil,size);mustOK(t,e)
   if !slices.Equal(material,refs){t.Fatal("page output drift",n)}
  }
 }
 da,db:=filepath.Join(a.root,"journal",journalPartPagesDir),filepath.Join(b.root,"journal",journalPartPagesDir)
 aa,e:=os.ReadDir(da);mustOK(t,e);bb,e:=os.ReadDir(db);mustOK(t,e)
 if len(aa)!=len(bb){t.Fatal("exact physical page membership changed")}
 for i,x:=range aa{
  if x.Name()!=bb[i].Name(){t.Fatal("page filename changed",x.Name(),bb[i].Name())}
  one,e:=os.ReadFile(filepath.Join(da,x.Name()));mustOK(t,e)
  two,e:=os.ReadFile(filepath.Join(db,x.Name()));mustOK(t,e)
  if !bytes.Equal(one,two){t.Fatal("page contents changed",x.Name())}
 }
 refs,size:=ma2441Refs(128)
 root,e:=b.writeJournalPartPages(refs,size);mustOK(t,e)
 f:=filepath.Join(db,root)
 good,e:=os.ReadFile(f);mustOK(t,e)
 for _,buf:=range [][]byte{good[:len(good)-1],append(bytes.Clone(good),0),bytes.Repeat([]byte("x"),len(good))}{
  mustOK(t,os.WriteFile(f,buf,0600))
  _,e:=b.writeJournalPartPages(refs,size)
  if e==nil||!strings.Contains(e.Error(),"existing multipart page has a mismatched digest"){t.Fatal("unexpected page mismatch status",e)}
  after,readErr:=os.ReadFile(f);mustOK(t,readErr)
  if !bytes.Equal(buf,after){t.Fatal("existing page was overwritten")}
 }
 mustOK(t,os.WriteFile(f,good,0600))
 final,e:=b.writeJournalPartPages(refs,size);mustOK(t,e)
 if final!=root{t.Fatal("restored exact page cannot be reused")}
}
