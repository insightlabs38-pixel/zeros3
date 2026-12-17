from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index("func (s *Store) submitRootCommits")
j=s.index("// txnGroupMaxBytes",i)
m=s[i:j]
old="""	for _, req := range reqs {
		req.done = make(chan struct{})
	}
	r.lead = make(chan struct{}, 1)
	q.mu.Lock()
	q.q = append(q.q, reqs...)"""
new="""	mode := rootSignalsMA4924.Load()
	switch mode {
	case 0:
		for _, req := range reqs {
			req.done = make(chan struct{})
		}
		r.lead = make(chan struct{}, 1)
		rootSignalChannelsMA4924.Add(int64(len(reqs)+1))
	case 1:
		r.done, r.lead = make(chan struct{}), make(chan struct{}, 1)
		rootSignalChannelsMA4924.Add(2)
	}
	q.mu.Lock()
	if mode == 2 && q.leading {
		r.done, r.lead = make(chan struct{}), make(chan struct{}, 1)
		rootSignalChannelsMA4924.Add(2)
	}
	q.q = append(q.q, reqs...)"""
assert m.count(old)==1
assert m.count("close(req.done)")==1
m=m.replace(old,new).replace("close(req.done)","if req.done != nil { close(req.done) }")
s=s[:i]+"""var rootSignalsMA4924 atomic.Int64
var rootSignalChannelsMA4924 atomic.Int64

"""+m+s[j:]
q.write_text(s)
