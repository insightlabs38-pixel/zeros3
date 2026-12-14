from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3011Omit atomic.Bool\n\n"
assert s.count(m)==1
s=s.replace(m,"",1)
m="ma3011Omit.Load() && ma3012SparseEdits(st.ChangedKeys, len(tp.refs))"
assert s.count(m)==1
s=s.replace(m,"deltaOmitUnusedShared(st.ChangedKeys, len(tp.refs))",1).replace("ma3012SparseEdits(","deltaOmitUnusedShared(",1)
assert "ma3011" not in s and "ma3012" not in s
Path(sys.argv[2]).write_text(s)
