from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) ListPartsPage(');b=s.index('// AbortMultipartUpload',a)
stock=s[a:b].replace('func (s *Store) ListPartsPage(','func (s *Store) ma2410StockPage(')
q=Path(sys.argv[2]).read_text()
x=q.index('func ma2407Upload(');y=q.index('func TestMA2407PartPageExact',x)
out='''package main

import ("math"; "reflect"; "sort"; "testing")

'''+stock+q[x:y].replace('ma2407','ma2410')+'''
func TestMA2410PartPagePreservesOrder(t *testing.T) {
 for _,shape:=range [][2]int{{0,1},{8,393},{128,78},{2499,4},{7849,1},{10000,1}} {
    s:=ma2410Upload(shape[0],shape[1])
    for _,outside:=range []bool{false,true}{
      if outside{
       // Defensive comparison of private typed state only; the accelerator
       // must not broaden the method's purpose by hiding historical inputs.
        s.uploads["u"].parts[10001]=&multipartPart{partNumber:10001,etag:"old-shape"}
        s.uploads["u"].parts[-3]=&multipartPart{partNumber:-3,etag:"old-shape"}
      }
      for _,marker:=range []int{math.MinInt,-1,0,1,63,64,1025,4433,8877,9999,10000,math.MaxInt}{
       for _,limit:=range []int{0,1,37,511,1000,10000,math.MaxInt}{
          want,e:=s.ma2410StockPage("b","k","u",marker,limit);mustOK(t,e)
          got,e:=s.ListPartsPage("b","k","u",marker,limit);mustOK(t,e)
          if !reflect.DeepEqual(want,got){t.Fatal("part page differs",shape,outside,marker,limit)}
       }
      }
    }
 }
}
'''
Path(sys.argv[3]).write_text(out)
