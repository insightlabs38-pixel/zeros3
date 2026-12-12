package main

import(
 "bytes"
 "fmt"
 "testing"
)

func TestMA2123ShortSealWriterExact(t *testing.T){
 splitJournalWriter(t)
 l:=newAuthLab(t)
 for i:=0;i<301;i++ {
   l.put(fmt.Sprintf("key-%04d",i),[]byte("exact survived staged-file verification"))
 }
 if e:=l.s.nsConsolidate(true);e!=nil{t.Fatal(e)}
 before:=df40Raw(t,l.s)
 cursor,e:=readJournalCursorJ1(l.s,nil)
 if e!=nil{t.Fatal(e)}
 rep:=df40Seal(t,l.s)
 if rep.NewSegments!=1||rep.NewStored<=0||rep.NewStored>=1<<20||int(rep.SealedEnd)!=len(before){t.Fatal("actual short segment writer",rep)}
 l.close()
 l.open()
 if got:=df40Raw(t,l.s);!bytes.Equal(before,got){t.Fatal("sealed logical bytes changed")}
 if got,e:=readJournalCursorJ1(l.s,&cursor);e!=nil||got!=cursor{t.Fatal("exact reopened cursor",e,got,cursor)}
 l.verifyOK("short seal exact staged and reopened")
 for _,k:=range []string{"key-0000","key-0100","key-0300"}{
   _,b,e:=l.s.GetObject("b",k)
   if e!=nil||!bytes.Equal(b,l.want[k]){t.Fatal("exact survivor",k,e)}
 }
}
