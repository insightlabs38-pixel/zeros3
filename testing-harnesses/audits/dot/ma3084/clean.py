from pathlib import Path
import hashlib,sys
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
a='''r := reqs[0]
	for _, req := range reqs {
		req.done = make(chan struct{})
	}
	r.lead = make(chan struct{}, 1)'''
c='''r := reqs[0]
	// rootGroupCut never splits this submission. Only its first member
	// waits; the leader records every result before closing the signal.
	r.done = make(chan struct{})
	r.lead = make(chan struct{}, 1)'''
assert s.count(a)==1
s=s.replace(a,c)
a='''for _, req := range batch {
			close(req.done)
		}'''
c='''for _, req := range batch {
			if req.done != nil {
				close(req.done)
			}
		}'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,c))
