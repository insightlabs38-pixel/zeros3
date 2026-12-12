from pathlib import Path
import sys
engine=Path(sys.argv[1]).read_text()
a=engine.index('func multipartETag(');b=engine.index('// multipartReader',a)
stock=engine[a:b].replace('func multipartETag(', 'func ma2416StockMultipartETag(')
t=Path(sys.argv[2]).read_text()
i=t.index('func ma2413Parts(');j=t.index('func TestMA2413ExactMultipartETag',i)
fixture=t[i:j].replace('ma2413','ma2416')
s='''package main
import ("crypto/md5";"encoding/hex";"fmt";"strconv";"strings";"testing")

'''+stock+fixture+'''
func TestMA2416ExactMultipartETag(t *testing.T){
 for _,n:=range []int{0,1,3,4,15,16,17,511,512,10000}{
    p:=ma2416Parts(n)
    expected,e:=ma2416StockMultipartETag(p);mustOK(t,e)
    got,e:=multipartETag(p);mustOK(t,e)
    if got!=expected{t.Fatal("completed object ETag differs",n,got,expected)}
 }
 p:=ma2416Parts(33)
 for _,bad:=range []string{"","0","0000000000000000000000000000000z","0000000000000000000000000000000000"}{
    p[16]=&multipartPart{partNumber:17,etag:bad}
    w,ew:=ma2416StockMultipartETag(p)
    g,eg:=multipartETag(p)
    if ew==nil||eg==nil||ew.Error()!=eg.Error()||w!=g{t.Fatal("stored tag error differs",eg,ew)}
 }
}
'''
Path(sys.argv[3]).write_text(s)
