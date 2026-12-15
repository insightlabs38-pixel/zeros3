from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='func (s *Store) expireMultipart(ctx context.Context, rule *multipartExpiryRule, now time.Time) (int, error) {'
assert s.count(p)==1
t='''var ma3528ExpiryWidth atomic.Int32

func (s *Store) ma3528ExpireGroups(ctx context.Context, rule *multipartExpiryRule, now time.Time, width int) (int,error) {
	pending:=s.eligibleMultipartExpiry(rule,now,maxMultipartExpiryPerPass)
	expired:=0
	for start:=0;start<len(pending);start+=width {
		if err:=ctx.Err();err!=nil{return expired,err}
		selected:=pending[start:min(len(pending),start+width)]
		err:=s.submitSerialMutation(func()error{
			if err:=ctx.Err();err!=nil{return err}
			s.commitMu.Lock();defer s.commitMu.Unlock()
			s.mu.Lock();defer s.mu.Unlock()
			frames:=make([]journalFrameIn,0,len(selected))
			ids:=make([]string,0,len(selected))
			for _,up:=range selected {
				if _,err:=s.lookupUploadLocked(up.bucket,up.key,up.uploadID);err!=nil {
					if errors.Is(err,errNoSuchUpload){continue}
					return err
				}
				payload,err:=json.Marshal(journalAbortMultipartPayload{UploadID:up.uploadID})
				if err!=nil{return err}
				frames=append(frames,journalFrameIn{recType:recordTypeAbortMultipartUpload,payload:payload})
				ids=append(ids,up.uploadID)
			}
			if len(frames)==0{return nil}
			appendErr:=func()error{
				s.mu.Unlock();defer s.mu.Lock()
				_,err:=s.journal.appendFrames(frames)
				return err
			}()
			if appendErr!=nil{return appendErr}
			for _,id:=range ids{delete(s.uploads,id)}
			expired+=len(ids)
			return nil
		})
		if err!=nil{return expired,err}
	}
	return expired,nil
}

'''
b.write_text(s.replace(p,t+p+'''
	if width:=int(ma3528ExpiryWidth.Load());width>1 {
		return s.ma3528ExpireGroups(ctx,rule,now,min(width,32))
	}
''',1))
