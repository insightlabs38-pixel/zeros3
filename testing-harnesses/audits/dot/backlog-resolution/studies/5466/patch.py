from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='''\tif err := head(&x.head); err != nil {
\t\treturn nil, err
\t}
\tend := &SQLEnd{}
\tvar b []byte
\tend.Stats, err = s.sqlRun(ctx, req, x, func(v []TypedValue) error {'''
replacement=''' return s.sqlEmitRows(ctx,req,x,head,row)
}

// sqlEmitRows executes a bound, leased question but does not release its sources.
func(s *Store)sqlEmitRows(ctx context.Context,req *SQLRequest,x *sqlQuestion,head func(*SQLHead)error,row func([]byte)error)(*SQLEnd,error){
 if err:=head(&x.head);err!=nil{return nil,err}
 end:=&SQLEnd{}
 var b []byte
 var err error
 end.Stats,err=s.sqlRun(ctx,req,x,func(v []TypedValue)error{'''
assert s.count(needle)==1;s=s.replace(needle,replacement)
s+='''
// SQLSeriesCut identifies one exact immutable generation of a capture series.
type SQLSeriesCut struct {
 Generation uint64 `json:"generation"`
 Commitment string `json:"commitment"`
}
// SQLSeriesRequest repeats an exact read-only query at explicit capture cuts.
// Window controls concurrently held plans (default 8, maximum 64), not total
// history length. Query must not override captured sources or publish output.
// Existing per-query memory/spill limits still apply.
type SQLSeriesRequest struct {
 Version int `json:"version"`
 Capture string `json:"capture"`
 Cuts []SQLSeriesCut `json:"cuts"`
 Query SQLRequest `json:"query"`
 Window int `json:"window,omitempty"`
}
type SQLSeriesHead struct {
 Capture SQLSeriesCut `json:"capture"`
 Created time.Time `json:"created"`
 Answer SQLHead `json:"answer"`
}
type SQLSeriesEnd struct {
 Completed int `json:"completed"`
 Rows int64 `json:"rows"`
}
type sqlSeriesHeld struct {
 capture *FileTreeReader
 head SQLSeriesHead
 question *sqlQuestion
 req SQLRequest
}
func releaseSQLSeriesHeld(held []sqlSeriesHeld){
 for _,c:=range held{
  if c.question!=nil{c.question.held.release()}
  c.capture.Close()
 }
}
// SQLSeries emits separate complete-cut receipts in the requested order. It
// preflights each window before emitting any member of that window. Earlier
// windows can be complete even if a later cut is pruned or fails. A caller
// must observe a nil returned error to claim the whole series is complete.
// Each row buffer is valid only during its callback, as with SQL.
func(s *Store)SQLSeries(ctx context.Context,req *SQLSeriesRequest,head func(*SQLSeriesHead)error,row func(uint64,[]byte)error,end func(uint64,*SQLEnd)error)(result SQLSeriesEnd,err error){
 if req==nil||req.Version!=sqlVersion||req.Query.Version!=sqlVersion||!validSnapshotUUID(req.Capture)||len(req.Cuts)==0||head==nil||row==nil||end==nil{return result,fmt.Errorf("%w: invalid capture series",errSQL)}
 series:=req.Capture
 cuts:=slices.Clone(req.Cuts)
 q:=req.Query
 q.Params=slices.Clone(q.Params)
 for i,p:=range q.Params{q.Params[i]=bytes.Clone(p)}
 if q.Capture!=""||q.Generation!=0||q.Cut!=""||len(q.From)!=0||q.Explain||q.Into!=nil{return result,fmt.Errorf("%w: capture series sources are explicit",errSQL)}
 q.From=nil
 window:=cmp.Or(req.Window,8)
 if window<1||window>64{return result,fmt.Errorf("%w: capture series window must be 1 to 64",errSQL)}
 for i,c:=range cuts{
  if c.Generation==0||i>0&&c.Generation<=cuts[i-1].Generation{return result,fmt.Errorf("%w: capture series generations must increase",errSQL)}
  if _,e:=decodeHexSHA256(c.Commitment);e!=nil{return result,fmt.Errorf("%w: capture series commitment",errSQL)}
 }
 o,_:=ctx.Value(ownScopeKey{}).(*owner)
 if e:=s.ownHas(o,"tree",series,errNoSuchFileTree);e!=nil{return result,e}
 var columns []SQLColumn
 for first:=0;first<len(cuts);{
  if e:=ctx.Err();e!=nil{return result,e}
  stop:=first+min(window,len(cuts)-first)
  err=func()error{
   held:=make([]sqlSeriesHeld,0,stop-first)
   defer func(){releaseSQLSeriesHeld(held)}()
   for _,cut:=range cuts[first:stop]{
    if e:=ctx.Err();e!=nil{return e}
    rd,e:=s.FileTreeOpenReader(series,cut.Generation);if e!=nil{return e}
    held=append(held,sqlSeriesHeld{capture:rd})
    c:=&held[len(held)-1]
    r,e:=captureRecordOf(rd);if e!=nil{return e}
    if hex.EncodeToString(rd.root.commit[:])!=cut.Commitment{return errSQLCut}
    c.req=q;c.req.Capture=series;c.req.Generation=cut.Generation
    x,e:=s.sqlAsk(ctx,&c.req);if e!=nil{return e}
    c.question=x
    for _,f:=range x.head.From{
     j:=slices.IndexFunc(r.Members,func(m CaptureMember)bool{return m.Name==f.Name})
     if j<0||r.Members[j].ID!=f.ID||r.Members[j].Generation!=f.Generation||r.Members[j].Commitment!=f.Commitment{return errSQLCut}
    }
    if columns==nil{columns=slices.Clone(x.head.Columns)}else if !slices.Equal(columns,x.head.Columns){return fmt.Errorf("%w: capture series answer schema changed",errSQL)}
    c.head=SQLSeriesHead{Capture:cut,Created:r.Created,Answer:x.head}
   }
   for i:=range held{
    c:=&held[i]
    if e:=ctx.Err();e!=nil{return e}
    gen:=c.capture.root.Gen
    finish,e:=s.sqlEmitRows(ctx,&c.req,c.question,func(*SQLHead)error{return head(&c.head)},func(b []byte)error{
     if e:=ctx.Err();e!=nil{return e}
     return row(gen,b)
    })
    if e!=nil{return e}
    if e=ctx.Err();e!=nil{return e}
    if finish.Rows<0||result.Rows>math.MaxInt64-finish.Rows{return fmt.Errorf("%w: capture series row count",errSQL)}
    rows:=finish.Rows
    if e=end(gen,finish);e!=nil{return e}
    result.Completed++;result.Rows+=rows
   }
   return nil
  }()
  if err!=nil{return result,err}
  first=stop
 }
 return result,nil
}
'''
a='''  -capture SERIES[@N]   the members of a capture are sources, by their names
  -cut DIGEST'''
b='''  -capture SERIES[@N]   the members of a capture are sources, by their names
  -series all|FILE   repeat across exact captures of SERIES (offline); FILE is JSON array of generation/commitment or a CaptureHistory
  -series-window N   number of capture plans preflighted together; 1-64, default 8, not total history length
                     series output is tagged JSON lines with per-cut and complete-series receipts (default json or -format history)
  -cut DIGEST'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\texplain, verbose, current := f.Bool("explain", false, "say how, and read nothing"), f.Bool("v", false, "say what was read"), f.Bool("current", false, "with -into: only if no source has changed")'''
b=''' seriesFile:=f.String("series","","all, or exact captures JSON file (-: stdin)")
 seriesWindow:=f.Int("series-window",0,"concurrent capture planning window")
'''+a
assert s.count(a)==1;s=s.replace(a,b)
a='''!slices.Contains([]string{"json", "csv", "arrays"}, *format)'''
b='''!slices.Contains([]string{"json","csv","arrays","history"},*format)'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\treq := &SQLRequest{Version: sqlVersion, Cut: *cut, Explain: *explain, Memory: *memory << 20, Spill: *spill << 20, From: map[string]SQLFrom{}}'''
b=''' if *seriesFile==""&&(*seriesWindow!=0||*format=="history"){return fmt.Errorf("%w: -series-window/-format history requires -series",errSQL)}
 if *seriesFile!=""{
  if *capture==""||strings.Contains(*capture,"@")||len(from)!=0||len(fields)!=0||len(indexes)!=0||*cut!=""||*explain||*current||*into!=""||*key!=""||*mode!=""||*expect!=0||(*format!="json"&&*format!="history"){return fmt.Errorf("%w: capture series requires -capture SERIES and read-only tagged JSON output without source overrides",errSQL)}
  if *seriesFile=="-"&&*file=="-"{return fmt.Errorf("%w: query and exact cuts cannot both use stdin",errSQL)}
  if _,on:=online();on{return fmt.Errorf("%w: exact capture series is offline only in this build",errSQL)}
 }
'''+a
assert s.count(a)==1;s=s.replace(a,b)
a='''\tout := bufio.NewWriterSize(stdout, 64<<10)
\tvar head *SQLHead'''
b=''' if *seriesFile!=""{
  req.Capture=""
  return sqlSeriesOffline(*dir,*capture,*seriesFile,*seriesWindow,req,stdin,stdout)
 }
 out:=bufio.NewWriterSize(stdout,64<<10)
 var head *SQLHead'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// sqlSeriesCuts reads exact entries without duplicating the input as a large
// raw JSON buffer. A CaptureHistory object must name the requested series.
func sqlSeriesCuts(r io.Reader,series string)(cuts []SQLSeriesCut,err error){
 d:=json.NewDecoder(r)
 t,e:=d.Token();if e!=nil{return nil,e}
 list:=func(open any)error{
  if open!=json.Delim('['){return fmt.Errorf("%w: expected capture cut array",errSQL)}
  for d.More(){var c SQLSeriesCut;if e:=d.Decode(&c);e!=nil{return e};cuts=append(cuts,c)}
  z,e:=d.Token();if e!=nil{return e};if z!=json.Delim(']'){return errSQL};return nil
 }
 switch t{
 case json.Delim('['):
  if e=list(t);e!=nil{return nil,e}
 case json.Delim('{'):
  seen:=map[string]bool{};var named string
  for d.More(){
   k,e:=d.Token();if e!=nil{return nil,e};name,ok:=k.(string);if !ok||seen[name]{return nil,fmt.Errorf("%w: duplicate or invalid capture history field",errSQL)};seen[name]=true
   switch name{
   case "series":if e=d.Decode(&named);e!=nil{return nil,e}
   case "generations":open,e:=d.Token();if e!=nil{return nil,e};if e=list(open);e!=nil{return nil,e}
   default:var skip json.RawMessage;if e=d.Decode(&skip);e!=nil{return nil,e}
   }
  }
  z,e:=d.Token();if e!=nil{return nil,e};if z!=json.Delim('}')||named!=series||!seen["generations"]{return nil,fmt.Errorf("%w: history does not name this capture series",errSQL)}
 default:return nil,fmt.Errorf("%w: expected exact cuts or capture history object",errSQL)
 }
 var trailing json.RawMessage
 if e=d.Decode(&trailing);e!=io.EOF{return nil,cmp.Or(e,fmt.Errorf("%w: trailing cut JSON",errSQL))}
 return cuts,nil
}
func sqlSeriesOffline(dir,series,file string,window int,query *SQLRequest,stdin io.Reader,stdout io.Writer)(err error){
 var cuts []SQLSeriesCut
 if file!="all"{
  r:=stdin
  if file!="-"{f,e:=os.Open(file);if e!=nil{return e};defer f.Close();r=f}
  var e error;cuts,e=sqlSeriesCuts(r,series);if e!=nil{return e}
 }
 if _,e:=os.Stat(filepath.Join(dir,"FORMAT.json"));e!=nil{return e}
 lock,e:=acquireStoreLock(dir,false);if e!=nil{return e};defer lock.release()
 s,e:=OpenStoreShared(dir);if e!=nil{return e};defer func(){err=errors.Join(err,s.Close())}()
 if file=="all"{h,e:=s.CaptureHistory(series);if e!=nil{return e};for _,g:=range h.Generations{cuts=append(cuts,SQLSeriesCut{Generation:g.Generation,Commitment:g.Commitment})}}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 out:=bufio.NewWriterSize(stdout,64<<10)
 wire:=json.NewEncoder(out)
 res,e:=s.SQLSeries(ctx,&SQLSeriesRequest{Version:sqlVersion,Capture:series,Cuts:cuts,Window:window,Query:*query},
  func(h *SQLSeriesHead)error{return wire.Encode(struct{Head *SQLSeriesHead `json:"head"`}{h})},
  func(g uint64,b []byte)error{return wire.Encode(struct{Generation uint64 `json:"generation"`;Row json.RawMessage `json:"row"`}{g,b})},
  func(g uint64,end *SQLEnd)error{return wire.Encode(struct{Generation uint64 `json:"generation"`;End *SQLEnd `json:"end"`}{g,end})})
 if e==nil{e=wire.Encode(struct{Complete SQLSeriesEnd `json:"complete"`}{res})}
 return errors.Join(e,out.Flush())
}
'''
p.write_text(s)
