from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
i=s.index('// authReplStep is one object')
s=s[:i]+'''// authAliasFrontier is a best-effort lookahead hint, not a cache of
// closures or authorization. It never waits for an earlier plan.
type authAliasFrontier struct {
	mu sync.Mutex
	rows []authAliasHint
}

type authAliasHint struct {
	root string
	seq int
}

func (f *authAliasFrontier) note(root string, seq, epoch int) bool {
	if root == "" {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.rows {
		if a.root == root && a.seq < seq && a.seq >= epoch {
			f.rows[seq%len(f.rows)] = authAliasHint{root, seq}
			return true
		}
	}
	f.rows[seq%len(f.rows)] = authAliasHint{root, seq}
	return false
}

'''+s[i:]
a=s.index('\tslots := make(chan struct{}, authReplLookahead)',s.index('func replicateAuthorityPipelined'))
b=s.index('\t// recent holds',a)
t=s[a:b]
assert t.count('var finished atomic.Int64')==1
t=t.replace('var finished atomic.Int64','var finished atomic.Int64\n\tfrontier := &authAliasFrontier{rows: make([]authAliasHint, authReplLookahead)}')
t=t.replace('for _, obj := range objects','for i, obj := range objects').replace('st.prepare(cfg, session)','st.prepare(cfg, session, frontier, i)')
s=s[:a]+t+s[b:]
once('func (st *authReplStep) prepare(cfg namespaceReplicateConfig, session *syncSession) {','func (st *authReplStep) prepare(cfg namespaceReplicateConfig, session *syncSession, frontier *authAliasFrontier, seq int) {')
once('''	prep, stats, used, err := prepareAuthorityReplicationBounded(st.p, authLookaheadSpoolCap)''','''	if st.p.desc.Authoritative && st.p.wouldTransferBytes > 0 &&
		frontier.note(st.p.desc.ObjectSHA256, seq, st.epoch) {
		st.deferClosure, st.final = true, false
		return
	}
	prep, stats, used, err := prepareAuthorityReplicationBounded(st.p, authLookaheadSpoolCap)''')
Path(sys.argv[2]).write_text(s)
