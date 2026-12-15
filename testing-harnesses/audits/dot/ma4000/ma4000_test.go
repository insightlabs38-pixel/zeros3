package main

import (
 "bytes"
 "fmt"
 "io"
 "slices"
 "strings"
 "testing"
)

func TestMA4000SpillIndexLifetime(t *testing.T){
 old:=repIXspoolMem;defer func(){repIXspoolMem=old}()
 repIXspoolMem=1<<20
 dir:=t.TempDir()
 const count=50000
 s,e:=repIXNewSortedRefSpool(dir,count,32<<20);mustOK(t,e);defer s.Close()
 dst,e:=repIXNewRefSpool(dir,32<<20);mustOK(t,e);defer dst.Close()
 type nested struct{pos,off int64;stream,cls byte;v string}
 v:=make([]nested,count)
 peak,after:=0,0
 for i:=range v{
   x:=nested{int64(i%511),int64(i%57),byte(i%7),byte(i%3),fmt.Sprintf("%06x+%s",i,strings.Repeat("q",2))}
   v[i]=x;mustOK(t,s.Append(x.pos,x.off,x.stream,x.cls,[]byte(x.v)))
   if s.f==nil{peak=max(peak,cap(s.index))}else{after=max(after,cap(s.index))}
 }
 if peak<=repIXsortRunRecords||after==0||after>repIXsortRunRecords{t.Fatalf("expected index detachment at actual spill, %d -> %d",peak,after)}
 slices.SortStableFunc(v,func(a,b nested)int{if a.pos<b.pos{return -1};if a.pos>b.pos{return 1};if a.off<b.off{return -1};if a.off>b.off{return 1};return 0})
 mustOK(t,s.CopySorted(dst));mustOK(t,dst.Rewind())
 for i,x:=range v{
  r,e:=dst.Next();mustOK(t,e)
  if r.Pos!=x.pos||r.Stream!=x.stream||r.Class!=x.cls||!bytes.Equal(r.Bytes,[]byte(x.v)){t.Fatalf("different sorted record %d",i)}
 }
 if _,e:=dst.Next();e!=io.EOF{t.Fatalf("trailing sorted data: %v",e)}
 t.Logf("MA4000 exact: %d real records; index capacity %d -> %d at spill",count,peak,after)
}
