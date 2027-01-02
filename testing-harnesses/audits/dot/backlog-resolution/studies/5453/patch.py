from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''	prices  qpPrices
}'''
b=''' prices qpPrices
 scalarAnswers sqlScalarAnswers
}'''
# Exact qpKnown declaration only.
i=s.index('type qpKnown struct');j=s.index('func qpKnownGet',i);part=s[i:j]
assert part.count(a)==1;s=s[:i]+part.replace(a,b)+s[j:]
a='''	end := &SQLEnd{}
	var b []byte
	end.Stats, err = s.sqlRun(ctx, req, x, func(v []TypedValue) error {'''
b=''' end:=&SQLEnd{}
 key,cacheable:=x.scalarAnswerKey(req)
 cache:=&s.vols.plans.scalarAnswers
 if cacheable{
  if e:=ctx.Err();e!=nil{return nil,e}
  if answer,ok:=cache.get(key);ok{
   if len(answer)>0{if e:=row(answer);e!=nil{return nil,e};end.Rows=1}
   stats:=sqlStats{Scans:[]*sqlScanned{},Plan:&BagStats{Op:"cache",How:"scalar-answer",Rows:end.Rows}}
   end.Stats,err=json.Marshal(&stats);return end,err
  }
 }
 var b,kept []byte
 end.Stats,err=s.sqlRun(ctx,req,x,func(v []TypedValue)error{'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		end.Rows++
		return row(append(b, ']'))
	})
	return end, err
}'''
b='''  end.Rows++
  b=append(b,']')
  if cacheable&&end.Rows==1&&len(b)<=sqlScalarAnswerMax{kept=bytes.Clone(b)}else{cacheable=false;kept=nil}
  return row(b)
 })
 if err==nil&&ctx.Err()==nil&&cacheable&&end.Rows<=1{cache.put(key,kept)}
 return end,err
}'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// Local result memo for deterministic scalar global aggregates. SQL has
// already bound names and pinned/authorized the exact cut before this runs.
// No explicit memory/spill request, publication, explain, unordered limit,
// floating aggregate or before-query is served out of this memo.
const sqlScalarAnswerMax=64<<10
const sqlScalarAnswerHalf=int64(2<<20)
type sqlScalarAnswers struct{
 mu sync.Mutex
 gen [2]map[[32]byte][]byte
 charge int64
}
func(c *sqlScalarAnswers)add(k [32]byte,b []byte){
 if _,ok:=c.gen[0][k];ok{return}
 n:=int64(len(b)+128)
 if n>sqlScalarAnswerHalf{return}
 if c.charge+n>sqlScalarAnswerHalf&&c.charge>0{c.gen=[2]map[[32]byte][]byte{nil,c.gen[0]};c.charge=0}
 if c.gen[0]==nil{c.gen[0]=map[[32]byte][]byte{}}
 c.gen[0][k]=b;c.charge+=n
}
func(c *sqlScalarAnswers)get(k [32]byte)([]byte,bool){
 c.mu.Lock();defer c.mu.Unlock()
 if b,ok:=c.gen[0][k];ok{return bytes.Clone(b),true}
 if b,ok:=c.gen[1][k];ok{c.add(k,b);return bytes.Clone(b),true}
 return nil,false
}
func(c *sqlScalarAnswers)put(k [32]byte,b []byte){
 c.mu.Lock();defer c.mu.Unlock();c.add(k,b) // b is a private copy, never lent
}
func(q *sqlQuestion)scalarAnswerKey(req *SQLRequest)(key [32]byte,ok bool){
 if req.Memory!=0||req.Spill!=0||req.Into!=nil||req.Explain||len(q.before)!=0||len(q.head.From)==0{return key,false}
 // Start narrowly with directly typed immutable records. Interpretations
 // of arbitrary JSON fields and external table schemas need their own proof.
 for _,v:=range q.held.srcs{r,yes:=v.handle.(*Relation);if !yes||r.rd==nil||r.typed==nil{return key,false}}
 r:=q.plan
 for r.op=="project"||r.op=="filter"{if len(r.in)!=1{return key,false};r=r.in[0]}
 if r.op!="group"||len(r.exprs)!=0||len(r.aggs)==0{return key,false}
 var check func(*sqlRel)bool
 check=func(r *sqlRel)bool{
  if r.op=="sort"{return false}
  for _,a:=range r.aggs{
   if a.op!="count"&&(a.arg==nil||a.arg.typ.Kind!=TypedInt64||a.op!="sum"&&a.op!="min"&&a.op!="max"){return false}
  }
  for _,x:=range r.in{if !check(x){return false}}
  return true
 }
 if !check(q.plan){return key,false}
 for _,id:=range q.plan.out{t:=q.b.cols[id].typ;if t.Kind!=TypedInt64&&!(t.Kind==TypedDecimal&&t.Scale==0&&t.Precision==38){return key,false}}
 // Cut/query digests bind names, root generation/commitment and literal
 // parameters. Include the caller's source interpretation and output
 // schema to avoid treating alternate source field declarations as equal.
 seal:=struct{
  Cut,Query string
  From []SQLSource
  Columns []SQLColumn
  Inputs map[string]SQLFrom
 }{q.head.Cut,q.head.Query,q.head.From,q.head.Columns,req.From}
 b,e:=json.Marshal(seal);if e!=nil{return key,false}
 return sha256.Sum256(b),true
}
'''
p.write_text(s)
