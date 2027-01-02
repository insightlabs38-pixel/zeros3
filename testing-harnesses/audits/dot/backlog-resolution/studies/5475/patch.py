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
s+='''
// SQLSeriesPublished names two atomically created typed collections: data
// rows and a receipt row for each exact capture, including zero-row answers.
type SQLSeriesPublished struct {
 Data SQLPublished `json:"data"`
 Receipts SQLPublished `json:"receipts"`
 Cuts int `json:"cuts"`
 Rows int64 `json:"rows"`
 ReceiptDigest string `json:"receipt_digest"`
}
type sqlSeriesReceipt struct{
 Generation uint64 `json:"_capture_gen"`
 Commitment string `json:"_capture_commitment"`
 Created string `json:"_capture_at"`
 Cut string `json:"_capture_cut"`
 Query string `json:"query"`
 Sources string `json:"sources"`
 Rows int64 `json:"rows"`
}
type sqlSeriesStage struct{to,id string;part VectorPart;bytes int}
func(s *Store)newSQLSeriesStage(ctx context.Context,schema *TypedSchema)(*sqlSeriesStage,error){
 to,id:=newUUIDv7(),newUUIDv7()
 l:=VectorLoad{To:to,Replace:true,Fixed:true,Op:"put",Source:"sql-series/"+newUUIDv7()}
 note,e:=l.note();if e!=nil{return nil,e}
 o,_:=ctx.Value(ownScopeKey{}).(*owner)
 if o!=nil{if e:=s.ownClaims([]ownClaim{{o,ownKey{"records",id}}});e!=nil{return nil,e}}
 if _,e=s.typedCreateAs(id,schema,note);e!=nil{return nil,e}
 return &sqlSeriesStage{to:to,id:id},nil
}
func(t *sqlSeriesStage)flush(s *Store)error{
 if len(t.part.Rows)==0{return nil}
 _,e:=s.VectorLoadPart(t.id,&t.part);if e!=nil{return e}
 t.part=VectorPart{At:t.part.At+int64(len(t.part.Rows))};t.bytes=0;return nil
}
func(t *sqlSeriesStage)add(s *Store,b []byte)error{
 t.part.Rows=append(t.part.Rows,b);t.bytes+=len(b)
 if t.bytes>=sqlPartBytes||len(t.part.Rows)>=sqlPartRows{return t.flush(s)}
 return nil
}
// sqlSeriesSchema adds explicit metadata without guessing output column
// identities. Date output is converted to its corresponding native midnight
// timestamp, as in ordinary SQLInto.
func sqlSeriesSchema(cols []SQLColumn)(*TypedSchema,[][]byte,[]bool,error){
 type field struct{Name string `json:"name"`;Type string `json:"type"`;Null bool `json:"nullable,omitempty"`}
 fields:=[]field{{Name:"_capture_gen",Type:"uint64"},{Name:"_capture_ordinal",Type:"int64"},{Name:"_capture_cut",Type:"text"}}
 names:=make([][]byte,len(cols));dates:=make([]bool,len(cols))
 for i,c:=range cols{
  if slices.ContainsFunc(fields,func(f field)bool{return f.Name==c.Name}){return nil,nil,nil,fmt.Errorf("%w: capture series column %q collides; give it another name (AS)",errSQL,c.Name)}
  t:=c.Type;if t=="date"{dates[i]=true;t="timestamp"}
  fields=append(fields,field{Name:c.Name,Type:t,Null:c.Null});names[i],_=json.Marshal(c.Name)
 }
 raw,e:=json.Marshal(map[string]any{"fields":fields,"key":[]string{"_capture_gen","_capture_ordinal"}});if e!=nil{return nil,nil,nil,e}
 schema:=&TypedSchema{};if e=schema.UnmarshalJSON(raw);e!=nil{return nil,nil,nil,e}
 return schema,names,dates,nil
}
// SQLSeriesInto retains a read-only SQLSeries query as two new typed roots.
// Incomplete streaming prefixes are not published; both roots become
// visible together in one existing native transaction. Receipt digest is
// over length-prefixed canonical JSON receipt objects in generation order.
// The retained output documents the cuts that were read; it is not a
// promise those original capture generations remain retained forever.
func(s *Store)SQLSeriesInto(ctx context.Context,req *SQLSeriesRequest)(published *SQLSeriesPublished,err error){
 if req==nil||s.sharedOpen{return nil,fmt.Errorf("%w: capture series publication requires a writable store",errSQL)}
 series:=req.Capture
 var data,receipts *sqlSeriesStage
 defer func(){
  for _,stage:=range []*sqlSeriesStage{data,receipts}{if stage!=nil{err=errors.Join(err,s.RecordsDelete(stage.id))}}
 }()
 var names [][]byte;var dates []bool
 var current sqlSeriesReceipt;var ordinal int64
 h:=sha256.New()
 result,e:=s.SQLSeries(ctx,req,func(x *SQLSeriesHead)error{
  if data==nil{
   sch,n,d,e:=sqlSeriesSchema(x.Answer.Columns);if e!=nil{return e}
   names,dates=n,d
   if data,e=s.newSQLSeriesStage(ctx,sch);e!=nil{return e}
   var receiptSchema TypedSchema
   if e=json.Unmarshal([]byte(`{"fields":[{"name":"_capture_gen","type":"uint64"},{"name":"_capture_commitment","type":"text"},{"name":"_capture_at","type":"text"},{"name":"_capture_cut","type":"text"},{"name":"query","type":"text"},{"name":"sources","type":"text"},{"name":"rows","type":"int64"}],"key":["_capture_gen"]}`),&receiptSchema);e!=nil{return e}
   if receipts,e=s.newSQLSeriesStage(ctx,&receiptSchema);e!=nil{return e}
  }
  sources,e:=json.Marshal(x.Answer.From);if e!=nil{return e}
  current=sqlSeriesReceipt{Generation:x.Capture.Generation,Commitment:x.Capture.Commitment,Created:x.Created.Format(time.RFC3339Nano),Cut:x.Answer.Cut,Query:x.Answer.Query,Sources:string(sources)}
  ordinal=0;return nil
 },func(g uint64,b []byte)error{
  if g!=current.Generation||ordinal==math.MaxInt64{return fmt.Errorf("%w: capture series row identity",errSQL)}
  var values []json.RawMessage
  if e:=json.Unmarshal(b,&values);e!=nil||len(values)!=len(names){return fmt.Errorf("%w: capture series answer row",errSQL)}
  ordinal++
  wire:=strconv.AppendUint([]byte(`{"_capture_gen":`),g,10)
  wire=strconv.AppendInt(append(wire,`,"_capture_ordinal":`...),ordinal,10)
  cut,e:=json.Marshal(current.Cut);if e!=nil{return e}
  wire=append(append(wire,`,"_capture_cut":`...),cut...)
  for i,v:=range values{
   if dates[i]&&string(v)!="null"{
    var date string;if e:=json.Unmarshal(v,&date);e!=nil{return e}
    at,e:=time.Parse("2006-01-02",date);if e!=nil{return e}
    v,e=json.Marshal(at.Format(time.RFC3339Nano));if e!=nil{return e}
   }
   wire=append(append(append(wire,','),names[i]...),':');wire=append(wire,v...)
  }
  wire=append(wire,'}')
  return data.add(s,wire)
 },func(g uint64,x *SQLEnd)error{
  if g!=current.Generation||x.Rows!=ordinal{return fmt.Errorf("%w: capture series receipt row count",errSQL)}
  current.Rows=ordinal;b,e:=json.Marshal(current);if e!=nil{return e}
  fmt.Fprintf(h,"%d:",len(b));h.Write(b)
  if e=receipts.add(s,b);e!=nil{return e}
  if e=data.flush(s);e!=nil{return e};return receipts.flush(s)
 })
 if e!=nil{return nil,e}
 if data==nil||receipts==nil{return nil,fmt.Errorf("%w: no capture series answer",errSQL)}
 if e=data.flush(s);e!=nil{return nil,e};if e=receipts.flush(s);e!=nil{return nil,e}
 digest:=hex.EncodeToString(h.Sum(nil))
 note,e:=json.Marshal(struct{
 Format string `json:"format"`;Series string `json:"series"`;Data string `json:"data"`;Receipts string `json:"receipts"`;Digest string `json:"receipt_digest"`;Cuts int `json:"cuts"`;Rows int64 `json:"rows"`
 }{"sql-series-receipts-1",series,data.to,receipts.to,digest,result.Completed,result.Rows})
 if e!=nil{return nil,e}
 wire,e:=json.Marshal(string(note));if e!=nil{return nil,e}
 txn:=TransactionRequest{Version:transactionVersionAPI}
 for _,stage:=range []*sqlSeriesStage{data,receipts}{
  root,e:=s.RecordsRootAt(stage.id,0);if e!=nil{return nil,e}
  txn.Roots=append(txn.Roots,TransactionRoot{Records:stage.to,Create:true,From:&TransactionFrom{ID:root.ID,Generation:root.Gen,Commitment:hex.EncodeToString(root.commit[:])},Note:wire})
 }
 if e=ctx.Err();e!=nil{return nil,e}
 tr,e:=s.Transact(ctx,txn);if e!=nil{return nil,e}
 published=&SQLSeriesPublished{Data:SQLPublished{Records:data.to,Created:true},Receipts:SQLPublished{Records:receipts.to,Created:true},Cuts:result.Completed,Rows:result.Rows,ReceiptDigest:digest}
 for _,x:=range tr.Roots{
  switch x.Records{case data.to:published.Data.Generation,published.Data.Commitment=x.Generation,x.Commitment
  case receipts.to:published.Receipts.Generation,published.Receipts.Commitment=x.Generation,x.Commitment}
 }
 if published.Data.Generation==0||published.Receipts.Generation==0{return published,fmt.Errorf("%w: capture series publication receipt incomplete",errSQL)}
 return published,nil
}
'''
p.write_text(s)
