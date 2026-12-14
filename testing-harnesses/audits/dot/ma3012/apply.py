from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="refs, _, err = deltaManifestDiff(tp.refs, bp.refs, !ma3011Omit.Load())"
assert s.count(m)==1
s=s.replace(m,"""omit := ma3011Omit.Load() && ma3012SparseEdits(st.ChangedKeys,len(tp.refs))
		refs, _, err = deltaManifestDiff(tp.refs, bp.refs, !omit)""",1)
m="var ma3011Omit atomic.Bool"
assert s.count(m)==1
s=s.replace(m,m+"""

func ma3012SparseEdits(edits, refs int) bool {
	return refs>0 && edits<=refs/8
}
""",1)
Path(sys.argv[2]).write_text(s)
