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
p.write_text(s)
