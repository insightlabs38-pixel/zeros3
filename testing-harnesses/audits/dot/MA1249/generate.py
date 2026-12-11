from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1246/src/ma1246_test.go').read_text().replace('ma1246','ma1249').replace('MA1246SinglePackUpload','MA1249SinglePackPasses')
s=s.replace('for arm := range 2 {','for arm := range 3 {').replace('mode := (pair + arm) % 2','mode := (pair + arm) % 3')
i=s.index('			for pair := range 5')
s=s[:i]+'''  truth:=sha256.New()
  nn,e:=io.Copy(truth,io.NewSectionReader(f,0,n));mustOK(t,e)
  if nn!=n{t.Fatal("pack proof incomplete")}
  native:=truth.Sum(nil)
'''+s[i:]
a=s.index('						// Both offload forms')
b=s.index('						wall := time.Since(start)',a)
s=s[:a]+'''      var a,z runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&a);start:=time.Now()
      expectedReads:=2*n
      var want []byte
      if mode!=2{
       h:=sha256.New()
       nn,e:=io.Copy(h,io.NewSectionReader(&view,0,n));mustOK(t,e)
       if nn!=n{t.Fatal("short hash pass")}
       want=h.Sum(nil)
       if mode==0{
        mustOK(t,rs.upload(ctx,key,io.NewSectionReader(&view,0,n),n))
       }else{
        ma1232PutPart(t,ctx,rs,key,"",&view,0,n,hex.EncodeToString(want))
       }
      }else{
       body:=make([]byte,n)
       _,e:=io.ReadFull(io.NewSectionReader(&view,0,n),body);mustOK(t,e)
       hash:=sha256.Sum256(body)
       want=hash[:]
       expectedReads=n
       mustOK(t,rs.once(ctx,http.MethodPut,rs.objectURL(key,""),body,hex.EncodeToString(want),nil,func(resp *http.Response)error{
        if resp.StatusCode!=http.StatusOK||resp.Header.Get("Etag")==""{return remoteStatusError(resp)}
        return nil
       }))
      }
'''+s[b:]
s=s.replace('!bytes.Equal(want, out.Sum(nil))','!bytes.Equal(want, native) || !bytes.Equal(native, out.Sum(nil))').replace('source.n.Load() != 2*n','source.n.Load() != expectedReads')
(p/'src/ma1249_test.go').write_text(s)
