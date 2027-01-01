from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
sub('"GET " + zeros3RecordsPrefix + "typed/field": true,','"GET " + zeros3RecordsPrefix + "typed/field": true, "GET " + zeros3RecordsPrefix + "typed/parquet": true,')
sub('if op == "GET typed/field" {\n\t\tb, size, sum, err := srv.store.typedPart(rawQuery)','''if op == "GET typed/parquet" {
    body,ok:=readBufferedBodyLimit(w,r,rawPath,check,recBodyMax);if !ok{return}
    if len(body)!=0{writeRecordsError(w,fmt.Errorf("%w: Parquet scan has no request body",errRecords));return}
    stream:=&typedParquetHTTPWriter{ctx:r.Context(),w:w}
    st,e:=srv.store.typedParquetScan(r.Context(),rawQuery,stream)
    if e!=nil{
      if !stream.started{writeRecordsError(w,e)}else{w.Header().Set("X-Zeros3-Scan-Complete","false")}
      return
    }
    w.Header().Set("X-Zeros3-Scan-Complete","true")
    w.Header().Set("X-Zeros3-Next",st.Next)
    w.Header().Set("X-Zeros3-Rows",strconv.Itoa(st.Rows))
    return
    }
    if op == "GET typed/field" {
        b, size, sum, err := srv.store.typedPart(rawQuery)''')
# Existing signed records reader's scope fence precedes this branch.
insert='''// typedParquetScan emits one standard Parquet scan page with an exact retained
// generation and the same typed selection and cursor as the JSON endpoint.
func (s *Store) typedParquetScan(ctx context.Context,rawQuery string,w io.Writer)(TypedScanned,error){
    v,id,gen:=recordsQuery(rawQuery,"q","compression");if v.err!=nil{return TypedScanned{},v.err}
    compression:=cmp.Or(v.q.Get("compression"),"snappy")
    if compression!="none"&&compression!="snappy"&&compression!="zstd"{return TypedScanned{},fmt.Errorf("%w: unknown Parquet compression %q",errRecords,compression)}
    q,err:=parseTypedQuery(v.q.Get("q"));if err!=nil{return TypedScanned{},err}
    if q.After!=""{c,e:=parseTypedCursor(q.After);if e!=nil{return TypedScanned{},e};if gen=cmp.Or(gen,c.gen);gen!=c.gen{return TypedScanned{},fmt.Errorf("%w: after belongs to generation %d",errRecords,c.gen)}}
    if e:=ctx.Err();e!=nil{return TypedScanned{},e}
    t,err:=s.TypedOpen(id,gen);if err!=nil{return TypedScanned{},err};defer t.Close()
    x:=TypedScan{Fields:q.Fields,Reverse:q.Reverse,Limit:q.Limit,MaxBytes:q.MaxBytes,Sizes:q.Sizes,After:q.After}
    for _,b:=range []struct{raw json.RawMessage;to *[]TypedValue}{{q.From,&x.From},{q.To,&x.To},{q.Prefix,&x.Prefix}}{if *b.to,err=t.schema.keyJSON(b.raw);err!=nil{return TypedScanned{},err}}
    return t.WriteParquet(&typedParquetContextWriter{ctx:ctx,w:w},x,2048,16<<20,compression)
}
type typedParquetContextWriter struct{ctx context.Context;w io.Writer}
func(w *typedParquetContextWriter)Write(b []byte)(int,error){if e:=w.ctx.Err();e!=nil{return 0,e};return w.w.Write(b)}
type typedParquetHTTPWriter struct{ctx context.Context;w http.ResponseWriter;started bool}
func(w *typedParquetHTTPWriter)Write(b []byte)(int,error){
 if e:=w.ctx.Err();e!=nil{return 0,e}
 if !w.started{
   w.w.Header().Set("Content-Type","application/vnd.apache.parquet");w.w.Header().Set("Cache-Control","no-store");w.w.Header().Add("Trailer","X-Zeros3-Scan-Complete, X-Zeros3-Next, X-Zeros3-Rows");w.started=true
 }
 return w.w.Write(b)
}
// typedParquetCLI writes one complete standard file per scan page, with the
// continuation separately. A partial online stream is never accepted as success.
func typedParquetCLI(ctx context.Context,dir string,online func()(syncClientConfig,bool),q url.Values,w io.Writer)(next string,err error){
 if cfg,ok:=online();ok{
   r,e:=cfg.signAndDoStream(ctx,http.MethodGet,zeros3RecordsPrefix+"typed/parquet?"+q.Encode(),nil,nil);if e!=nil{return "",e};defer r.Body.Close()
   if r.StatusCode!=http.StatusOK{b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "",e};return "",volReplyError("typed parquet",r,b)}
   if r.Header.Get("Content-Type")!="application/vnd.apache.parquet"{return "",fmt.Errorf("%w: server did not return Parquet",errRecords)}
   if _,e=io.Copy(w,r.Body);e!=nil{return "",e};if r.Trailer.Get("X-Zeros3-Scan-Complete")!="true"{return "",fmt.Errorf("%w: incomplete Parquet scan (missing success trailer)",errRecords)}
   return r.Trailer.Get("X-Zeros3-Next"),nil
 }
 if _,e:=os.Stat(filepath.Join(dir,"FORMAT.json"));e!=nil{return "",e}
 lock,e:=acquireStoreLock(dir,false);if e!=nil{return "",e};defer lock.release()
 s,e:=OpenStoreShared(dir);if e!=nil{return "",e};defer func(){err=errors.Join(err,s.Close())}()
 st,e:=s.typedParquetScan(ctx,q.Encode(),w);return st.Next,e
}

'''
sub('// typedPart answers "GET typed/field": bytes of one text or binary field.',insert+'// typedPart answers "GET typed/field": bytes of one text or binary field.')
sub('  field ID KEY FIELD [-gen N] [-offset N] [-length N]   the bytes of a text or binary field\n','  parquet ID [-gen N] [-fields A,B] [-from KEY] [-to KEY] [-prefix KEY] [-limit N] [-after NEXT] [-compression snappy|none|zstd]\n                                    one standard Parquet file; continuation on standard error\n  field ID KEY FIELD [-gen N] [-offset N] [-length N]   the bytes of a text or binary field\n')
sub('"get": 2, "scan": 1, "field": 3, "diff": 1','"get": 2, "scan": 1, "parquet": 1, "field": 3, "diff": 1')
sub('f := flag.NewFlagSet("typed "+cmd, flag.ExitOnError)\n\tf.Usage','f := flag.NewFlagSet("typed "+cmd, flag.ExitOnError)\n    var compression *string\n    if cmd=="parquet"{compression=f.String("compression","snappy","Parquet page compression: snappy, none, zstd")}\n\tf.Usage')
sub('call, closeStore := recordsTarget(cmd, *dir, online, cmd == "create" || cmd == "evolve" || cmd == "load" || cmd == "batch", cmd == "create", fail)','''if cmd=="parquet"{
   ask.From,ask.To,ask.Prefix=raw(*from),raw(*to),raw(*prefix)
   b,e:=json.Marshal(ask);fail(e);q.Set("q",string(b));q.Set("compression",*compression)
   next,e:=typedParquetCLI(context.Background(),*dir,online,q,os.Stdout);fail(e)
   if next!=""{fmt.Fprintln(os.Stderr,next)};return
 }
 call, closeStore := recordsTarget(cmd, *dir, online, cmd == "create" || cmd == "evolve" || cmd == "load" || cmd == "batch", cmd == "create", fail)''')
Path(sys.argv[2]).write_text(s)
