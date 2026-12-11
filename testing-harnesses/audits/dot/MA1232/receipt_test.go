package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/xml";"fmt";"io";"net/http";"net/url";"os";"sort";"sync";"testing";"time")

type ma1232Extent struct{reader io.ReaderAt;end int64}
type ma1232View struct{parts []ma1232Extent;size int64}
func(v *ma1232View)add(r io.ReaderAt,n int64){v.size+=n;v.parts=append(v.parts,ma1232Extent{r,v.size})}
func(v *ma1232View)ReadAt(p []byte,off int64)(int,error){
 if off<0{return 0,fmt.Errorf("negative extent offset")}
 done:=0
 for len(p)>0{
  i:=sort.Search(len(v.parts),func(i int)bool{return v.parts[i].end>off})
  if i>=len(v.parts){return done,io.EOF}
  start:=int64(0);if i!=0{start=v.parts[i-1].end}
  n:=min(v.parts[i].end-off,int64(len(p)))
  got,err:=v.parts[i].reader.ReadAt(p[:n],off-start)
  done+=got
  if int64(got)!=n{if err==nil{err=io.ErrUnexpectedEOF};return done,err}
  if err!=nil&&err!=io.EOF{return done,err}
  p,off=p[got:],off+int64(got)
 }
 return done,nil
}
type ma1232Body struct{io.Reader;once sync.Once;done chan struct{}}
func(b *ma1232Body)Close()error{b.once.Do(func(){close(b.done)});return nil}
type ma1232Part struct{Number int `xml:"PartNumber"`;ETag string `xml:"ETag"`}
func ma1232PutPart(t *testing.T,ctx context.Context,rs *remoteStore,key,query string,v *ma1232View,off,n int64,digest string)string{
 target:=rs.objectURL(key,query)
 endpoint,e:=url.Parse(target);mustOK(t,e)
 if endpoint.Hostname()!="127.0.0.1"&&endpoint.Hostname()!="::1"{t.Fatal("fixture must remain loopback")}
 body:=&ma1232Body{Reader:io.NewSectionReader(v,off,n),done:make(chan struct{})}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPut,target,body)
 if e!=nil{body.Close();t.Fatal(e)}
 req.ContentLength=n
 if e=signSigV4Request(req,rs.creds,rs.cfg.Region,digest,time.Now());e!=nil{body.Close();t.Fatal(e)}
 resp,e:=rs.http.Do(req)
 if resp!=nil{_,_=io.Copy(io.Discard,resp.Body);mustOK(t,resp.Body.Close())}
 select{case <-body.done:case <-ctx.Done():t.Fatal("request-body close did not finish")}
 mustOK(t,e)
 if resp==nil||resp.StatusCode!=http.StatusOK||resp.Header.Get("ETag")==""{t.Fatal("part not accepted",resp)}
 return resp.Header.Get("ETag")
}
func TestMA1232ReplayableMultipart(t *testing.T){
 backend:=newDF22Remote(t);root:=t.TempDir();df22Init(t,root,backend,"ma1232")
 rs,e:=remoteStoreFor(root);mustOK(t,e);defer closeRemoteStore(root)
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 var view ma1232View
 var data []*os.File;var sizes []int64
 for _,path:=range []string{"../../lr430/inputs/curl-8.14.1.tar.gz","../../lr442/inputs/pingora-0.6.0.tar.gz","../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"}{
  f,e:=os.Open(path);mustOK(t,e);defer f.Close()
  st,e:=f.Stat();mustOK(t,e);data,sizes=append(data,f),append(sizes,st.Size())
 }
 for copyIndex:=0;copyIndex<3;copyIndex++{for i,f:=range data{view.add(f,sizes[i])}}
 end:=[]byte("LR451 loopback composite trailer");view.add(bytes.NewReader(end),int64(len(end)))
 if view.size<=remotePartBytes{t.Fatal("multipart control too small")}
 h,q:=sha256.New(),sha256.New();scratch:=make([]byte,64<<10)
 type piece struct{off,n int64;digest string}
 var pieces []piece
 for at:=int64(0);at<view.size;at+=remotePartBytes{
  n:=min(remotePartBytes,view.size-at);q.Reset()
  written,e:=io.CopyBuffer(io.MultiWriter(h,q),io.NewSectionReader(&view,at,n),scratch);mustOK(t,e)
  if written!=n{t.Fatal("part digest short scan")}
  pieces=append(pieces,piece{at,n,hex.EncodeToString(q.Sum(nil))})
 }
 expected:=hex.EncodeToString(h.Sum(nil))
 // Same bytes sent through the incumbent buffered library path.
 mustOK(t,rs.upload(ctx,"buffered",io.NewSectionReader(&view,0,view.size),view.size))
 var start struct{UploadID string `xml:"UploadId"`}
 mustOK(t,rs.post(ctx,"replayable","uploads",nil,&start))
 if start.UploadID==""{t.Fatal("missing upload ID")}
 id:=url.QueryEscape(start.UploadID)
 var done []ma1232Part
 for i,p:=range pieces{
  tag:=ma1232PutPart(t,ctx,rs,"replayable",fmt.Sprintf("partNumber=%d&uploadId=%s",i+1,id),&view,p.off,p.n,p.digest)
  done=append(done,ma1232Part{i+1,tag})
 }
 body,e:=xml.Marshal(struct{XMLName xml.Name `xml:"CompleteMultipartUpload"`;Parts []ma1232Part `xml:"Part"`}{Parts:done});mustOK(t,e)
 var completed struct{Key string `xml:"Key"`}
 mustOK(t,rs.post(ctx,"replayable","uploadId="+id,body,&completed))
 for _,k:=range []string{"buffered","replayable"}{
  n,e:=rs.head(ctx,k);mustOK(t,e);if n!=view.size{t.Fatal("origin size differs",k,n,view.size)}
  var verify hashForMA1232
  mustOK(t,rs.stream(ctx,k,view.size,func()io.Writer{verify.h=sha256.New();return verify.h}))
  if hex.EncodeToString(verify.h.Sum(nil))!=expected{t.Fatal("origin content differs",k)}
 }
 t.Logf("exact signed loopback object=%d parts=%d tail=%d sha=%s",view.size,len(pieces),pieces[len(pieces)-1].n,expected)
}
type hashForMA1232 struct{h interface{io.Writer;Sum([]byte)[]byte}}
