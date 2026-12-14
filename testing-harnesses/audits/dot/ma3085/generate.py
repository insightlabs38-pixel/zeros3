from pathlib import Path
import sys,hashlib
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
i=s.index("func (s *Store) runRootCommits(")
j=s.index("\n// commitObjectRootSerial",i)
old=s[i:j]
want=old.replace("runRootCommits(","ma3085Unified(",1)
def change(a,b):
    global want
    assert want.count(a)==1,a
    want=want.replace(a,b)
change("""view := map[viewKey]*objectEntry{} // what earlier requests of this batch will have committed
	histView := map[string][]*historyVersionEntry{}""","""type plannedRoot struct {
        entry *objectEntry
        pending *histPending
    }
    view:=map[viewKey]plannedRoot{}""")
change("cur, planned := view[key]","root, planned := view[key]\n            cur:=root.entry")
change("""ck := nsKey(r.bucket, r.key)
			prior, seen := histView[ck]""","""var prior []*historyVersionEntry
            seen:=root.pending!=nil
            if seen {prior=root.pending.list}""")
change("view[key], histView[ck] = nil, hist.list","view[key]=plannedRoot{pending:hist}")
change("""view[key] = r.entry
			if hist != nil {
				histView[ck] = hist.list
			}""","""root.entry=r.entry
            if hist!=nil{root.pending=hist}
            view[key]=root""")
entry="""var ma3085Arm atomic.Uint32
func (s *Store) runRootCommits(batch []*rootCommitReq) {
    if ma3085Arm.Load()==1{s.ma3085Unified(batch);return}
    s.ma3085Stock(batch)
}
"""
s=s[:i]+entry+old.replace("runRootCommits(","ma3085Stock(",1)+want+s[j:]
Path(sys.argv[2]).write_text(s)
