from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def set1(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new)
set1('var ma2999Mode atomic.Int32\nvar ma3000ReuseDescriptor atomic.Bool\n\n','')
set1('scratch != nil && ma3000ReuseDescriptor.Load()', 'scratch != nil')
set1('''	var buf []byte
	if ma2999Mode.Load()&2 == 0 {
		buf = make([]byte, metaPageLimit+1)
	}''','\tvar buf []byte')
set1('''			var reused []snapshotRoot
			if ma2999Mode.Load()&1 != 0 {
				reused = out[i].roots
			}
			s.snapMemoAttachRoots(e.id, e.memo, e.desc, reused)''','''			s.snapMemoAttachRoots(e.id, e.memo, len(e.desc.Entries), out[i].roots)''')
a,b=s.index('// snapMemoAttachRoots gives'),s.index('\n// snapshotRootSet is')
old=s[a:b]
i=old.index('\ts.snapMemoMu.Lock()')
s=s[:a]+'''// snapMemoAttachRoots shares an already validated immutable root slice with
// the memo that was created by the same descriptor decode. A partial slice
// is never memoized; published memos are replaced rather than modified.
func (s *Store) snapMemoAttachRoots(id string, m *snapshotMemo, entries int, roots []snapshotRoot) {
	if len(roots)!=entries {return}
	cost:=int64(len(roots))*64
	for _,e:=range roots {cost+=int64(len(e.key)+len(e.uuid))}
'''+old[i:]+s[b:]
assert "ma2999" not in s and "ma3000" not in s
Path(sys.argv[2]).write_text(s)
