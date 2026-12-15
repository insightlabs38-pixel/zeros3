from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) submitRootCommits(')
j=s.index('// txnGroupMaxBytes bounds',i)
v=s[i:j]
p='''	q.mu.Unlock()
	defer func() {
		p := recover()'''
assert v.count(p)==1
v=v.replace(p,'''	q.mu.Unlock()
    leadEnd,released:=0,0
    if ma3405EarlyNotify.Load(){
        leadEnd=1
        for leadEnd<len(batch)&&batch[leadEnd].lead==nil{leadEnd++}
        released=leadEnd
    }
    signalFollowers:=func(processed int){
        if leadEnd==0{return}
        limit:=ma3405NotifyLimit(batch,processed)
        for released<limit{
            close(batch[released].done)
            released++
        }
    }
	defer func() {
		p := recover()''')
p='''			for _, req := range batch {
				req.err = err
			}
		}
		for _, req := range batch {
			close(req.done)
		}'''
assert v.count(p)==1
v=v.replace(p,'''			for i, req := range batch {
                if i<leadEnd||i>=released{req.err = err}
			}
		}
		for i, req := range batch {
            if i<leadEnd||i>=released{close(req.done)}
		}''')
p='''			start++
			continue'''
assert v.count(p)==1
v=v.replace(p,'''			start++
            signalFollowers(start)
			continue''')
p='''		s.runRootCommits(batch[start:end])
		start = end'''
assert v.count(p)==1
v=v.replace(p,'''		s.runRootCommits(batch[start:end])
		start = end
        signalFollowers(start)''')
prefix='''var ma3405EarlyNotify atomic.Bool

func ma3405NotifyLimit(batch []*rootCommitReq, end int) int {
    // Waiters for bulk submissions use the first request as their signal.
    // Release only a prefix ending at a logical submission boundary.
    for end>0&&end<len(batch)&&batch[end].lead==nil{end--}
    return end
}

'''
b.write_text(s[:i]+prefix+v+s[j:])
