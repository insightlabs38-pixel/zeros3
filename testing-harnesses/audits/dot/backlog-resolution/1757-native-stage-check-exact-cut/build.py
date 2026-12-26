from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	rows      int
}

// apply adds the stage's changes'''
assert s.count(needle)==1
s=s.replace(needle,'''	rows      int
    capture bool // only a check needs the snapshot of precisely these rows
    complete bool
    entries []snapshotEntryV1
    objects,deletions,bytes int64
}

// apply adds the stage's changes''',1)
a=s.index('func (x *stagePlan) apply(');b=s.index('// stageTry',a)
t=s[a:b]
needle='''	if err := p.below("s3://"+bucket+"/", func(key string, k *transactionKey) error {
		if key == stageRecordKey'''
assert needle in t
t=t.replace(needle,'''	if err := p.below("s3://"+bucket+"/", func(key string, k *transactionKey) error {
        if x.capture{x.entries=append(x.entries,snapshotEntryOf(key,k.cur))}
		if key == stageRecordKey''',1)
needle='rows = append(rows, row{b, name, gone, k})'
assert needle in t
t=t.replace(needle,needle+'''
        if x.capture{if gone{x.deletions++}else{x.objects++;x.bytes+=k.cur.size}}
''',1)
needle='''	for _, b := range bases {
		fmt.Fprintf(h,'''
assert needle in t
t=t.replace(needle,'''	x.complete=true
	for _, b := range bases {
		fmt.Fprintf(h,''',1)
s=s[:a]+t+s[b:]
needle='func (s *Store) stageTry(r *StageRecord, bases []*stageBase) (x stagePlan, res TransactionResult, err error) {'
assert s.count(needle)==1
s=s.replace(needle,'''func (s *Store) stageTry(r *StageRecord,bases []*stageBase)(stagePlan,TransactionResult,error){
 return s.stageTryMode(r,bases,false)
}
func (s *Store) stageTryMode(r *StageRecord, bases []*stageBase,capture bool) (x stagePlan, res TransactionResult, err error) {
 x.capture=capture''',1)
a=s.index('func (s *Store) stageCheck(');b=s.index('// stageCheckID',a)
t=s[a:b]
t=t.replace('if err := s.stagePrune(r.ID);','defer s.beginOp()() // exact selected rows may become historical before their check snapshot is published\n if err := s.stagePrune(r.ID);',1)
t=t.replace('x, plan, err := s.stageTry(r, bases)','x, plan, err := s.stageTryMode(r,bases,true)',1)
needle='''	res.Conflicts, res.Refused = x.conflicts, x.refused'''
assert needle in t
t=t.replace(needle,'''	if x.complete{res.Objects,res.Deletions,res.Bytes=x.objects,x.deletions,x.bytes}
	res.Conflicts, res.Refused = x.conflicts, x.refused''',1)
needle='''	var read atomic.Int64
	root := func(a archiveRoot) error {'''
assert needle in t
t=t.replace(needle,'''    prepared,selected,selectErr:=s.stagePrepared(r,&x)
    if selectErr!=nil{res.Refused=append(res.Refused,selectErr.Error())}
    fireTestHook(hookStageCheckCut)
	var read atomic.Int64
	root := func(a archiveRoot,expected string) error {''',1)
needle='''		if err == nil && (c.Damage > 0 || len(c.Manifests) > 0) {'''
assert needle in t
t=t.replace(needle,'''		if err==nil&&expected!=""&&c.Commitment!=expected{
          res.Refused=append(res.Refused,fmt.Sprintf("the staged %s changed before verification",a.Kind))
        }
		if err == nil && (c.Damage > 0 || len(c.Manifests) > 0) {''',1)
t=t.replace('if res.Objects > 0 {','if x.complete&&res.Objects > 0 {',1)
needle='''		if err := s.publishSnapshotOf(id, res.Bucket); err != nil {
			return nil, err
		}
		err := root(archiveRoot{Kind: "snapshot", ID: id})'''
assert needle in t
t=t.replace(needle,'''		d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:id,CreatedAt:time.Now().UTC(),SourceBucket:res.Bucket,Entries:x.entries}
        frame,err:=encodeSnapshotDescriptor(d)
        if err!=nil{return nil,err}
        data,_,err:=s.snapshotForm(d,frame)
        if err!=nil{return nil,err}
        err=func()error{
          s.snapshotMu.Lock();defer s.snapshotMu.Unlock()
          if _,e:=s.readSnapshotSummaryLocked(id);e==nil{return stageErr("check snapshot %s appeared meanwhile",id)}else if !errors.Is(e,errNoSuchSnapshot){return e}
          return s.publishSnapshotFrame(id,data)
        }()
        if err!=nil{return nil,err}
        fireTestHook(hookStageCheckSnapshot)
        sum:=sha256.Sum256(frame)
        err = root(archiveRoot{Kind: "snapshot", ID: id},hex.EncodeToString(sum[:]))''',1)
needle='''		if err := root(archiveRoot{Kind: y.Kind, ID: y.Staged}); err != nil {'''
assert needle in t
t=t.replace(needle,'''		if i>=len(selected.Roots){continue}
        from:=selected.Roots[i].From
        if err := root(archiveRoot{Kind: y.Kind, ID:from.ID,Generation:from.Generation},from.Commitment); err != nil {''',1)
needle='''		if res.Prepared, _, err = s.stagePrepared(r, &x); err != nil {
			return nil, err
		}'''
assert needle in t
t=t.replace(needle,'''		res.Prepared=prepared''',1)
s=s[:a]+'''const hookStageCheckCut="stage-check-cut"
const hookStageCheckSnapshot="stage-check-snapshot"

'''+t+s[b:]
Path('/tmp/zs-resume/studies/1757/modified.go.txt').write_text(s)
