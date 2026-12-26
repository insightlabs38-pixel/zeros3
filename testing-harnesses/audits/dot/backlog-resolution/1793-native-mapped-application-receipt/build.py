from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''type CaptureApplyMappedRequest struct {
	Version'''
assert s.count(a)==1;s=s.replace(a,'''type CaptureApplyMappedRequest struct {
	Operation string `json:"operation,omitempty"` // optional stable local transaction receipt ID
	Version''')
a='''	if e := ctx.Err(); e != nil {
		return nil, e
	}
	// Pin the record itself'''
assert s.count(a)==1;s=s.replace(a,'''	if e := ctx.Err(); e != nil {
		return nil, e
	}
	var op *operation
	var digest [32]byte
	if q.Operation!="" {
		if q.DryRun{return nil,capErr("a dry run has no operation ID")}
		op,err=s.newOperation("","","capture-mapped-apply",q.Operation)
		if err!=nil{return nil,err}
		defer op.end()
		data,e:=json.Marshal(q);if e!=nil{return nil,e};digest=sha256.Sum256(data)
		rec,e:=op.beginTransaction(digest);if e!=nil{return nil,e}
		if rec!=nil {
			var res TransactionResult
			if e=json.Unmarshal([]byte(rec.contentType),&res);e!=nil{return nil,e}
			res.Operation=op.outcome
			return &CaptureApplyMappedResult{Series:q.Series,Generation:q.Generation,Commitment:q.Commitment,Previous:q.Previous,Result:res},nil
		}
	}
	// Pin the record itself''')
a='''	req := TransactionRequest{Version: 2, DryRun: q.DryRun}
	var scopes []string'''
assert s.count(a)==1;s=s.replace(a,'''	req := TransactionRequest{Version: 2, DryRun: q.DryRun,op:op,digest:digest}
	var scopes []string''')
a='''	res, e := s.Transact(ctx, req)
	if e != nil {
		return nil, e
	}
	return &CaptureApplyMappedResult'''
assert s.count(a)==1;s=s.replace(a,'''	res, e := s.Transact(ctx, req)
	if e != nil {
		return nil, e
	}
	if op!=nil{op.done(res.Transaction!="");res.Operation=op.outcome}
	return &CaptureApplyMappedResult''')
Path(sys.argv[2]).write_text(s)
