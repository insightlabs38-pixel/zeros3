from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	Note  json.RawMessage    `json:"note,omitempty"`  // volume: as for a commit'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    Receipt *TransactionRootReceipt `json:"receipt,omitempty"` // tree: exact identities of selected earlier participants
''',1)
needle='// TransactionFrom names a generation of the same kind whose content the new one has.'
helper='''// TransactionRootReceipt adds one ordinary file to a tree after its
// selected earlier roots have been staged. Participants are zero-based
// indexes in the request; only that request's roots can be named.
type TransactionRootReceipt struct {
 Path string `json:"path"`
 Participants []int `json:"participants"`
}
type transactionReceiptRow struct {
 RequestIndex int `json:"request_index"`
 TransactionRooted
}
type transactionRootReceiptFile struct {
 Version int `json:"version"`
 Roots []transactionReceiptRow `json:"roots"`
}
func (r *TransactionRootReceipt) put(made []TransactionRooted)(FileTreeOp,error){
 out:=transactionRootReceiptFile{Version:1,Roots:make([]transactionReceiptRow,0,len(r.Participants))}
 for _,i:=range r.Participants{
   if i<0||i>=len(made)||made[i].Generation==0||made[i].Commitment==""{return FileTreeOp{},txnErr("receipt participant %d is not staged",i)}
   out.Roots=append(out.Roots,transactionReceiptRow{RequestIndex:i,TransactionRooted:made[i]})
 }
 b,e:=json.Marshal(out);if e!=nil{return FileTreeOp{},e}
 text:=string(b)
 return FileTreeOp{Op:"put",Path:r.Path,Text:&text},nil
}

'''
assert s.count(needle)==1
s=s.replace(needle,helper+needle,1)
needle='''		seen[rootTxnKey(k, id)] = true
		for j := range r.Do {'''
assert s.count(needle)==1
s=s.replace(needle,'''		seen[rootTxnKey(k, id)] = true
        if p:=r.Receipt;p!=nil{
          if k!=fileTreeKind||r.From!=nil||r.last!=nil||!fs.ValidPath(p.Path)||p.Path=="."||len(p.Participants)==0||len(p.Participants)>i{
            return bad("a receipt needs a tree file path and earlier root participants, without from")
          }
          var refs [rootTxnMax]bool
          for _,j:=range p.Participants{
            if j<0||j>=i||refs[j]{return bad("receipt participant %d must name a distinct earlier request root",j)}
            refs[j]=true
          }
        }
		for j := range r.Do {''',1)
a=s.index('func (s *Store) stageRoots(');b=s.index('func (x *rootTxn) results()',a)
t=s[a:b]
t=t.replace('if p.q.last != nil {\n\t\t\tcontinue','if p.q.last != nil || p.q.Receipt!=nil {\n\t\t\tcontinue',1)
needle='''		if p.q.last == nil {
			continue
		}
		if p.q.Do, err = p.q.last(x.results()); err == nil {
			err = p.fill(ctx)
		}'''
assert needle in t
t=t.replace(needle,'''		if p.q.last==nil&&p.q.Receipt==nil{continue}
        if p.q.Receipt!=nil{
          op,e:=p.q.Receipt.put(x.results())
          if e!=nil{err=e}else{
            // Do not mutate request-owned operations; retry keeps the same
            // declarative request/digest and generates a fresh receipt cut.
            copyRoot:=*p.q
            copyRoot.Do=append(slices.Clone(copyRoot.Do),op)
            p.q=&copyRoot
            err=p.fill(ctx)
          }
        }else if p.q.Do,err=p.q.last(x.results());err==nil{err=p.fill(ctx)}''',1)
s=s[:a]+t+s[b:]
Path('/tmp/zs-resume/studies/1760/modified.go.txt').write_text(s)
