from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
marker="func (s *Store) expireMultipart(ctx context.Context, rule *multipartExpiryRule, now time.Time) (int, error) {"
assert s.count(marker)==1
s=s.replace(marker,marker+'''
    if ma3221Group.Load(){return s.ma3221ExpireCandidates(ctx,s.eligibleMultipartExpiry(rule,now,maxMultipartExpiryPerPass))}
''')
mark="func (o MaintOptions) encoding() packEncoding {"
assert s.count(mark)==1
s=s.replace(mark,'''
var ma3221Group atomic.Bool

func (s *Store) ma3221ExpireCandidates(ctx context.Context, candidates []*multipartUpload)(total int,err error){
    const groupSize=16
    for len(candidates)>0{
        chunk:=candidates[:min(groupSize,len(candidates))]
        candidates=candidates[len(chunk):]
        err=s.submitSerialMutation(func()error{
            if err:=ctx.Err();err!=nil{return err}
            s.commitMu.Lock()
            defer s.commitMu.Unlock()
            s.mu.Lock()
            defer s.mu.Unlock()
            var recs [groupSize]journalFrameIn
            var ids [groupSize]string
            n:=0
            for _,old:=range chunk{
                up,err:=s.lookupUploadLocked(old.bucket,old.key,old.uploadID)
                if errors.Is(err,errNoSuchUpload){continue}
                if err!=nil{return err}
                if up.createdAt!=old.createdAt{continue}
                payload,err:=json.Marshal(journalAbortMultipartPayload{UploadID:old.uploadID})
                if err!=nil{return err}
                recs[n]=journalFrameIn{recType:recordTypeAbortMultipartUpload,payload:payload}
                ids[n]=old.uploadID
                n++
            }
            if n==0{return nil}
            _,err:=func()(uint64,error){
                s.mu.Unlock()
                defer s.mu.Lock()
                return s.journal.appendFrames(recs[:n])
            }()
            if err!=nil{return err}
            for _,id:=range ids[:n]{delete(s.uploads,id)}
            total+=n
            return nil
        })
        if err!=nil{return total,err}
    }
    return total,nil
}

'''+mark)
b.write_text(s)
