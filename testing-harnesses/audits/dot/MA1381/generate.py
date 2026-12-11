from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a='func (srv *Server) handleListObjectsV2('
i=s.index(a)
s=s[:i]+'''// Wide LIST pages can recycle their XML body scratch. Only two idle
// buffers, each at most 256 KiB, are retained by the process. Writes and
// allocation never wait for a buffer, and short or long pages do not use it.
const (
 listXMLReuseMin = 64<<10
 listXMLReuseMax = 256<<10
)
var listXMLBuffers = make(chan []byte,2)

func listXMLBorrow(size int)[]byte{
 select{
 case b:=<-listXMLBuffers:
   if cap(b)>=size {return b[:0]}
   listXMLRecycle(b)
 default:
 }
 _,capacity:=bufClass(size)
 return make([]byte,0,capacity)
}

func listXMLRecycle(b []byte){
 select{case listXMLBuffers<-b[:0]:default:}
}

'''+s[i:]
i=s.index(a)
a='b := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''var b []byte
 if size>=listXMLReuseMin&&size<=listXMLReuseMax {
   b=listXMLBorrow(size)
   // Capture the borrowed slice, not any larger overflow allocation after append.
   defer listXMLRecycle(b)
 }else{
   b=make([]byte,0,size)
 }
 b=append(b,xml.Header+"<ListBucketResult>"...)''',1)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1376/src/ma1376_xml_pool_linux_test.go').read_text()
t=t.replace('ma1376','ma1381').replace('MA1376','MA1381').replace('test-only','')
t=t.replace('"runtime"\n','').replace('"time"\n','')
t=t.replace('t.Cleanup(func() { ma1381XMLMode.Store(0) })','')
i=t.index('\n\t\t\tfor pair := range 7')
j=t.index('\n\t\t\tif shape == "wide"',i)
t=t[:i]+'''
            for range 12{
                 w:=newSink()
                 run(w)
                 resp:=doSignedRequest(t,server.Client(),server.URL,signer,http.MethodGet,"/b?"+q,nil,nil)
                 out,e:=io.ReadAll(resp.Body);mustOK(t,e);mustOK(t,resp.Body.Close())
                 if resp.StatusCode!=200||sha256.Sum256(out)!=expect||len(out)!=base.n{t.Fatal("signed response mismatch")}
            }
'''+t[j:]
t=t.replace('ma1381XMLMode.Store(2)','')
assert 'XMLMode' not in t
t+='''
func TestMA1381IdleBound(t *testing.T){
   a:=listXMLBorrow(65<<10)
   b:=listXMLBorrow(180<<10)
   c:=listXMLBorrow(250<<10)
   for _,w:=range [][]byte{a,b,c} {
     if cap(w)>listXMLReuseMax{t.Fatal("oversized idle slot")}
     listXMLRecycle(w)
   }
   if len(listXMLBuffers)!=2{t.Fatal("unexpected two-slot reuse bound")}
}
'''
(p/'src/ma1381_xml_pool_test.go').write_text(t)
