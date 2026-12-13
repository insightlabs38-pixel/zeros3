from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
once('func prepareAuthorityReplication(p replicationPlan) (prep *authPrepared, stats syncStats, used bool, err error) {','''func prepareAuthorityReplication(p replicationPlan) (*authPrepared, syncStats, bool, error) {
	return prepareAuthorityReplicationBounded(p, 0)
}

var errAuthorityLookaheadDeferred = errors.New("replicate: authority closure not staged ahead of its commit")

// The order head may still transfer any compatible native closure. Only
// speculative files use this extra cap; count-bounded lookahead otherwise
// permits multiple multi-GiB spools even though only one can be imported.
var authLookaheadSpoolCap int64 = 16 << 20

func prepareAuthorityReplicationBounded(p replicationPlan, staged int64) (prep *authPrepared, stats syncStats, used bool, err error) {''')
a=s.index('func prepareAuthorityReplicationBounded'); b=s.index('// commit imports a prepared closure',a)
t=s[a:b]
key='''	// Signing needs the whole request digest before the import starts.'''
assert t.count(key)==1
t=t.replace(key,'''	// The exporter normally provides an exact byte length. Unknown or
	// larger bodies still work, but only at the head of the ordered queue.
	if staged > 0 {
		room := staged - int64(len(header)) - 4
		if response.ContentLength < 0 || response.ContentLength > room {
			return nil, stats, false, errAuthorityLookaheadDeferred
		}
	}

'''+key)
key='''	limit := budget + 1'''
assert t.count(key)==1
t=t.replace(key,key+'''
	if staged > 0 {
		limit = min(limit, staged-int64(len(header))-4+1)
	}''')
key='''	if n >= budget {'''
assert t.count(key)==1
t=t.replace(key,'''	if staged > 0 && n > staged-int64(len(header))-4 {
		return nil, stats, false, errAuthorityLookaheadDeferred
	}
'''+key)
s=s[:a]+t+s[b:]
a=s.index('type authReplStep struct'); b=s.index('var errNativeBatchSize',a)
t=s[a:b]
key='''	prep'''
i=t.index(key)
t=t[:i]+'''	deferClosure bool
'''+t[i:]
assert t.count('prep, stats, used, err := prepareAuthorityReplication(st.p)')==1
t=t.replace('prep, stats, used, err := prepareAuthorityReplication(st.p)','prep, stats, used, err := prepareAuthorityReplicationBounded(st.p, authLookaheadSpoolCap)')
key='''	switch {
	case err != nil:'''
assert t.count(key)==1
t=t.replace(key,'''	switch {
	case errors.Is(err, errAuthorityLookaheadDeferred):
		st.deferClosure, st.final = true, false
	case err != nil:''')
t=t.replace('defer st.prep.close()','defer func() { st.prep.close() }()')
key='''	if st.prep != nil {
		stats, used, err := st.prep.commit(st.p)'''
assert t.count(key)==1
t=t.replace(key,'''	if st.deferClosure {
		prep, stats, used, err := prepareAuthorityReplication(st.p)
		if err != nil || used {
			st.stats, st.err = stats, err
			return
		}
		st.prep, st.native = prep, stats
	}
	if st.prep != nil {
		stats, used, err := st.prep.commit(st.p)''')
s=s[:a]+t+s[b:]
Path(sys.argv[2]).write_text(s)
