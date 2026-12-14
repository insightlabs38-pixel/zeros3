from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
needle="func (r *maintRunner) loop(ctx context.Context) {"
assert s.count(needle)==1
body='''// ma3219ExpiryMemo belongs exclusively to a serialized runner loop.
// Journal mutation remains authoritative; no on-disk or per-upload state.
type ma3219ExpiryMemo struct {
    store *Store
    rules multipartExpiryRule
    off int64
    seq uint64
    valid,found bool
    first time.Time
}

func (m *ma3219ExpiryMemo) due(s *Store,rule *multipartExpiryRule,now time.Time)bool {
    if rule==nil{return false}
    cutoff:=now.UTC().Truncate(24*time.Hour).AddDate(0,0,-rule.Days)
    s.commitMu.Lock()
    s.mu.Lock()
    off,seq:=s.journal.writeOffset,s.journal.nextSeq-1
    // The journal position and map mutation share the publication cut.
    s.commitMu.Unlock()
    defer s.mu.Unlock()
    if m.valid&&m.store==s&&m.off==off&&m.seq==seq&&m.rules==*rule {
        return m.found&&m.first.Before(cutoff)
    }
    *m=ma3219ExpiryMemo{valid:true,store:s,off:off,seq:seq,rules:*rule}
    for _,up:=range s.uploads{
        if up.bucket!=rule.Bucket||!strings.HasPrefix(up.key,rule.Prefix){continue}
        if up.createdAt.Before(cutoff){m.valid=false;return true}
        if !m.found||up.createdAt.Before(m.first){m.first,m.found=up.createdAt,true}
    }
    return m.found&&m.first.Before(cutoff)
}

'''
s=s.replace(needle,body+needle+"\n\tvar idleExpiry ma3219ExpiryMemo")
needle="len(r.s.eligibleMultipartExpiry(r.opt.MultipartExpiry, time.Now(), 1)) == 0"
assert s.count(needle)==1
b.write_text(s.replace(needle,"!idleExpiry.due(r.s,r.opt.MultipartExpiry,time.Now())"))
