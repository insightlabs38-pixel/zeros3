from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) ListMultipartUploads(');b=s.index('// multipartETag',a)
stock=s[a:b].replace('func (s *Store) ListMultipartUploads(', 'func (s *Store) ma2411StockMultipartUploads(')
t=Path(sys.argv[2]).read_text()
a=t.index('func ma2408Uploads(');b=t.index('func TestMA2408UploadListExact(',a)
fixture=t[a:b].replace('ma2408','ma2411')
body='''func TestMA2411ExactCursorFilter(t *testing.T) {
 s:=ma2411Uploads(8192)
 for _,prefix:=range []string{"","account-","account-01/","account-10/00000"}{
  for _,delim:=range []string{"","/","||"}{
   for _,after:=range []string{"","account-00/","account-01/00021/file","account-01/00050","account-10/00100||file","z"}{
    for _,id:=range []string{"","00002000","99999999"}{
     for _,limit:=range []int{0,1,2,19,1000}{
        want,e:=s.ma2411StockMultipartUploads("b",prefix,delim,after,id,limit);mustOK(t,e)
        got,e:=s.ListMultipartUploads("b",prefix,delim,after,id,limit);mustOK(t,e)
        if !reflect.DeepEqual(want,got){t.Fatalf("page differs prefix=%q delim=%q marker=%q id=%q max=%d",prefix,delim,after,id,limit)}
     }
    }
   }
  }
 }
 if _,e:=s.ListMultipartUploads("absent","","","","",0);e!=errNoSuchBucket{t.Fatal("bucket validation skipped",e)}
}
'''
imports='''package main

import ("fmt";"reflect";"sort";"strings";"testing")

'''
Path(sys.argv[3]).write_text(imports+stock+fixture+body)
