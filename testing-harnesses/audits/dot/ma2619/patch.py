from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('\tslots := make(chan struct{}, authReplLookahead)',s.index('func replicateAuthorityPipelined'))
b=s.index('\t// recent holds',a)
before=s[a:b]
assert '.prepare(cfg, session)' in before
s=s[:a]+'''	slots := make(chan struct{}, authReplLookahead)
	order := make(chan *authReplStep, authReplLookahead)
	type admission struct {
		st *authReplStep
		planned chan bool
		seq int
	}
	planned := make(chan admission, authReplLookahead)
	var finished atomic.Int64
	go func() {
		defer close(planned)
		for i, obj := range objects {
			slots <- struct{}{}
			st := &authReplStep{key: obj.Key, epoch: int(finished.Load()), ready: make(chan struct{})}
			entry := admission{st, make(chan bool, 1), i}
			go func() { entry.planned <- st.planPrefix(cfg, session) }()
			planned <- entry
		}
	}()
	go func() {
		// Observe verified source descriptors in listing order, but launch
		// independent exports as soon as their predecessors are admitted.
		// A sibling digest planned before its predecessor settled waits for
		// ordered publication, which re-prices it after any delivered chunks.
		type priorRoot struct { root string; seq int }
		roots := make([]priorRoot, authReplLookahead)
		for entry := range planned {
			st := entry.st
			ok := <-entry.planned
			pos := entry.seq % len(roots)
			if !ok {
				roots[pos] = priorRoot{}
				close(st.ready)
			} else {
				root := ""
				if st.p.desc.Authoritative && st.p.wouldTransferBytes > 0 {
					root = st.p.desc.ObjectSHA256
				}
				same := false
				for _, prior := range roots {
					if root != "" && prior.root == root && prior.seq >= st.epoch {
						same = true
						break
					}
				}
				roots[pos] = priorRoot{root, entry.seq}
				if same {
					st.deferClosure, st.final = true, false
					close(st.ready)
				} else {
					go func() {
						defer close(st.ready)
						st.prepareClosure()
					}()
				}
			}
			order <- st
		}
	}()
'''+s[b:]
a=s.index('// prepare runs the reading prefix'); b=s.index('// finish publishes',a)
t=s[a:b]
x,y=t.split('\tprep, stats, used, err :=',1)
x=x.replace('// prepare runs the reading prefix of one object\'s replication.','// planPrefix runs the independent discovery, descriptor and negotiation stage.')
old='func (st *authReplStep) prepare(cfg namespaceReplicateConfig, session *syncSession) {'
assert x.count(old)==1
x=x.replace(old,'func (st *authReplStep) planPrefix(cfg namespaceReplicateConfig, session *syncSession) bool {')
assert x.count('\t\treturn\n')==2
x=x.replace('\t\treturn\n','\t\treturn false\n')
s=s[:a]+x+'''	return true
}

func (st *authReplStep) prepareClosure() {
	prep, stats, used, err :='''+y+s[b:]
Path(sys.argv[2]).write_text(s)
