from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
sub('// plain refuses ordinary batches on what they would spoil:', '''// RecordsTransform calculates an ordinary batch from the exact current head
// after taking the same collection lock as native commits and transactions.
// The callback borrows a read-only reader only until it returns; do not
// close it, retain it, or re-enter store mutations from the callback. A nil
// batch means no change. Cancellation is checked before admission, after the
// callback and before mutating; once atomic application starts its result is
// returned normally. No externally held writer lease or automatic retry.
func (s *Store) RecordsTransform(ctx context.Context,id string,fn func(*RecordsReader)(*RecordBatch,error))(*RecordBatchResult,error){
    if fn==nil{return nil,fmt.Errorf("%w: transform needs a callback",errRecords)}
    if s.sharedOpen{return nil,errors.New("records: the store is open read-only")}
    if e:=ctx.Err();e!=nil{return nil,e};unlock,e:=s.recLockFor(ctx,id);if e!=nil{return nil,e};defer unlock()
    if e=ctx.Err();e!=nil{return nil,e};defer s.beginOp()()
    rd,e:=s.RecordsOpen(id,0);if e!=nil{return nil,e};defer rd.Close()
    if e=rd.root.plain(false);e!=nil{return nil,e}
    b,e:=fn(rd);if e!=nil{return nil,e};if e=ctx.Err();e!=nil{return nil,e};if b==nil{return &RecordBatchResult{Root:rd.root},nil}
    if b.index||b.over!=nil{return nil,fmt.Errorf("%w: transform requires an ordinary batch",errRecords)}
    if e=b.check();e!=nil{return nil,e};if b.Expect!=0&&b.Expect!=rd.root.Gen{return nil,errRecordsConflict}
    if e=ctx.Err();e!=nil{return nil,e};return s.recApply(rd,b,nil)
}

// plain refuses ordinary batches on what they would spoil:''')
needle='''	rb, mark, res, err := t.stage(b)
	if err != nil || len(rb.Ops) == 0 {
		return res, err
	}
	did, err := s.recApply(rd, rb, mark)'''
sub(needle,'''    return s.typedCommitHead(context.Background(),t,b)
}

// TypedTransform is RecordsTransform over typed rows and schema evolution;
// staging and the ordinary native record publish path are shared with
// TypedCommit. The local callback must only read and return a batch.
func (s *Store) TypedTransform(ctx context.Context,id string,fn func(*TypedReader)(*TypedBatch,error))(*TypedBatchResult,error){
    if fn==nil{return nil,fmt.Errorf("%w: typed transform needs a callback",errRecords)}
    if s.sharedOpen{return nil,errors.New("records: the store is open read-only")}
    if e:=ctx.Err();e!=nil{return nil,e};unlock,e:=s.recLockFor(ctx,id);if e!=nil{return nil,e};defer unlock()
    if e=ctx.Err();e!=nil{return nil,e};defer s.beginOp()()
    rd,e:=s.RecordsOpen(id,0);if e!=nil{return nil,e};defer rd.Close();t,e:=typedReaderOf(rd);if e!=nil{return nil,e}
    b,e:=fn(t);if e!=nil{return nil,e};if e=ctx.Err();e!=nil{return nil,e};if b==nil{return &TypedBatchResult{Root:rd.root},nil}
    if e=b.check();e!=nil{return nil,e};return s.typedCommitHead(ctx,t,b)
}

func (s *Store) typedCommitHead(ctx context.Context,t *TypedReader,b *TypedBatch)(*TypedBatchResult,error){
    if e:=ctx.Err();e!=nil{return nil,e}
    rb,mark,res,err:=t.stage(b)
    if err!=nil{return res,err};if e:=ctx.Err();e!=nil{return nil,e};if len(rb.Ops)==0{return res,nil}
    did,err:=s.recApply(t.rd,rb,mark)''')
Path(sys.argv[2]).write_text(s)
