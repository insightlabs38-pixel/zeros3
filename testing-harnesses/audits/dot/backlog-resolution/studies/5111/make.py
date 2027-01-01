from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
needle='''	if op == "GET typed/field" {
		b, size, sum, err := srv.store.typedPart(rawQuery)'''
sub(needle,'''    if op == "GET typed/scan" {
        if q, err := url.ParseQuery(rawQuery); err == nil && q.Has("format") {
            if q.Get("format") != "arrow" { writeRecordsError(w,fmt.Errorf("%w: scan format must be arrow",errRecords));return }
            body,ok:=readBufferedBodyLimit(w,r,rawPath,check,recBodyMax);if !ok{return};if len(body)!=0{writeRecordsError(w,fmt.Errorf("%w: a binary scan has no request body",errRecords));return}
            stream:=&typedArrowHTTPWriter{ctx:r.Context(),w:w}
            st,e:=srv.store.typedArrowScan(r.Context(),rawQuery,stream)
            if e!=nil {if !stream.started{writeRecordsError(w,e)}else{w.Header().Set("X-Zeros3-Scan-Complete","false")};return}
            w.Header().Set("X-Zeros3-Scan-Complete","true");w.Header().Set("X-Zeros3-Next",st.Next);w.Header().Set("X-Zeros3-Rows",strconv.Itoa(st.Rows));return
        }
    }
'''+needle)
insert='''// typedArrowScan uses the same scan selection and continuation semantics as
// the JSON endpoint. The authenticated handler has already applied ownRecords.
func (s *Store) typedArrowScan(ctx context.Context,rawQuery string,w io.Writer)(TypedScanned,error){
    v,id,gen:=recordsQuery(rawQuery,"q","format");if v.err!=nil{return TypedScanned{},v.err}
    if v.q.Get("format")!="arrow"{return TypedScanned{},fmt.Errorf("%w: scan format must be arrow",errRecords)}
    q,err:=parseTypedQuery(v.q.Get("q"));if err!=nil{return TypedScanned{},err}
    if q.After!=""{c,e:=parseTypedCursor(q.After);if e!=nil{return TypedScanned{},e};if gen=cmp.Or(gen,c.gen);gen!=c.gen{return TypedScanned{},fmt.Errorf("%w: after belongs to generation %d",errRecords,c.gen)}}
    if e:=ctx.Err();e!=nil{return TypedScanned{},e}
    t,err:=s.TypedOpen(id,gen);if err!=nil{return TypedScanned{},err};defer t.Close()
    x:=TypedScan{Fields:q.Fields,Reverse:q.Reverse,Limit:q.Limit,MaxBytes:q.MaxBytes,Sizes:q.Sizes,After:q.After}
    for _,b:=range []struct{raw json.RawMessage;to *[]TypedValue}{{q.From,&x.From},{q.To,&x.To},{q.Prefix,&x.Prefix}}{if *b.to,err=t.schema.keyJSON(b.raw);err!=nil{return TypedScanned{},err}}
    return t.WriteArrowIPC(&typedArrowContextWriter{ctx:ctx,w:w},x,1024,16<<20)
}

type typedArrowContextWriter struct{ctx context.Context;w io.Writer}
func (w *typedArrowContextWriter) Write(b []byte)(int,error){if e:=w.ctx.Err();e!=nil{return 0,e};return w.w.Write(b)}

type typedArrowHTTPWriter struct{ctx context.Context;w http.ResponseWriter;started bool}
func (w *typedArrowHTTPWriter) Write(b []byte)(int,error){
    if e:=w.ctx.Err();e!=nil{return 0,e}
    if !w.started{w.w.Header().Set("Content-Type","application/vnd.apache.arrow.stream");w.w.Header().Set("Cache-Control","private, no-store");w.w.Header().Set("Trailer","X-Zeros3-Scan-Complete, X-Zeros3-Next, X-Zeros3-Rows");w.started=true}
    return w.w.Write(b)
}

// typedArrowCLI emits one complete IPC stream per scan page, never concatenates
// independently framed streams. Online success requires the completion trailer;
// the continuation is printed separately by the command.
func typedArrowCLI(ctx context.Context,dir string,online func()(syncClientConfig,bool),q url.Values,w io.Writer)(next string,err error){
    if cfg,ok:=online();ok{
        r,e:=cfg.signAndDoStream(ctx,http.MethodGet,zeros3RecordsPrefix+"typed/scan?"+q.Encode(),nil,nil);if e!=nil{return "",e};defer r.Body.Close()
        if r.StatusCode!=http.StatusOK{b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "",e};return "",volReplyError("typed scan",r,b)}
        if r.Header.Get("Content-Type")!="application/vnd.apache.arrow.stream"{return "",fmt.Errorf("%w: server did not return Arrow IPC",errRecords)}
        if _,e=io.Copy(w,r.Body);e!=nil{return "",e};if r.Trailer.Get("X-Zeros3-Scan-Complete")!="true"{return "",fmt.Errorf("%w: incomplete Arrow scan (missing success trailer)",errRecords)}
        return r.Trailer.Get("X-Zeros3-Next"),nil
    }
    if _,e:=os.Stat(filepath.Join(dir,"FORMAT.json"));e!=nil{return "",e};lock,e:=acquireStoreLock(dir,false);if e!=nil{return "",e};defer lock.release()
    s,e:=OpenStoreShared(dir);if e!=nil{return "",e};defer func(){err=errors.Join(err,s.Close())}()
    st,e:=s.typedArrowScan(ctx,q.Encode(),w);return st.Next,e
}

'''
sub('// typedPart answers "GET typed/field": bytes of one text or binary field.',insert+'// typedPart answers "GET typed/field": bytes of one text or binary field.')
sub('with -limit, what goes on after them is the last line of standard error\n  field ID KEY FIELD','with -limit, what goes on after them is the last line of standard error; -format arrow writes one IPC page\n  field ID KEY FIELD')
# Scope flag to runTyped only.
a=s.index('func runTyped(args []string)');b=s.index('// recordsTarget opens',a);x=s[a:b];needle='fields := f.String("fields", "", "only these fields, by name, separated by commas")';assert x.count(needle)==1;x=x.replace(needle,needle+'\n format := f.String("format","json","scan: json rows or one arrow IPC page")')
needle='call, closeStore := recordsTarget(cmd, *dir, online,';assert x.count(needle)==1;x=x.replace(needle,'''if *format!="json" {
        if *format!="arrow"||cmd!="scan"{fail(fmt.Errorf("%w: -format arrow is for typed scan",errRecords))}
        ask.From,ask.To,ask.Prefix=raw(*from),raw(*to),raw(*prefix);b,err:=json.Marshal(ask);fail(err);q.Set("q",string(b));q.Set("format","arrow")
        next,err:=typedArrowCLI(context.Background(),*dir,online,q,os.Stdout);fail(err);if next!=""{fmt.Fprintln(os.Stderr,next)};return
    }
    '''+needle);s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
