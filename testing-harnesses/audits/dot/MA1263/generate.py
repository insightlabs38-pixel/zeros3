from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1252/src/ma1252_test.go').read_text().replace('ma1252','ma1263').replace('MA1252','MA1263')
s=s.replace('"net/http"','"net/http"\n"net/url"')
a=s.index('						expectedReads := 2 * n')
b=s.index('						wall := time.Since(start)',a)
s=s[:a]+'''      expectedReads:=2*n
      h:=sha256.New()
      nn,e:=io.Copy(h,io.NewSectionReader(&view,0,n));mustOK(t,e)
      if nn!=n{t.Fatal("short hash pass")}
      want:=h.Sum(nil)
      switch mode {
      case 0:
       mustOK(t,rs.upload(ctx,key,io.NewSectionReader(&view,0,n),n))
      case 1:
       ma1232PutPart(t,ctx,rs,key,"",&view,0,n,hex.EncodeToString(want))
      case 2:
       ma1263Bounce(t,ctx,rs,key,&view,n,hex.EncodeToString(want))
      }
'''+s[b:]
s=s.replace('"MA1263ClientAllocation"','"MA1263ClientAllocation"')
s+='''
func ma1263Bounce(t *testing.T,ctx context.Context,rs *remoteStore,key string,v *ma1232View,n int64,hash string){
 target:=rs.objectURL(key,"")
 end,e:=url.Parse(target);mustOK(t,e)
 if end.Hostname()!="127.0.0.1"&&end.Hostname()!="::1"{t.Fatal("no non-loopback endpoint")}
 body:=NewStream(v,0,n)
 wait:=func(){
  body.Close()
  select{case <-body.Drained():case <-ctx.Done():t.Error("local source did not drain")}
 }
 defer wait()
 req,e:=http.NewRequestWithContext(ctx,http.MethodPut,target,body);mustOK(t,e)
 req.ContentLength=n
 mustOK(t,signSigV4Request(req,rs.creds,rs.cfg.Region,hash,time.Now()))
 rsp,e:=rs.http.Do(req);mustOK(t,e)
 defer rsp.Body.Close()
 if rsp.StatusCode!=http.StatusOK||rsp.Header.Get("Etag")==""{t.Fatal("signed bounce upload not accepted",rsp.StatusCode)}
 _,e=io.Copy(io.Discard,rsp.Body);mustOK(t,e)
}
'''
(p/'src/ma1263_test.go').write_text(s)
helper=(p.parent/'ma1262/body.go').read_text().replace('package bodytest','package main',1)
(p/'src/ma1263_body_test.go').write_text(helper)
