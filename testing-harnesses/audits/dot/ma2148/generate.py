from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='''outside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'''
new='''// Only the deciding tomb can expose an older frame from a
            // group outside this rewrite. Keep the decision under the
            // same index lock as its winning location.
            outside := w == e.loc && e.loc.kind == agTombFrame &&
                slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'''
assert s.count(old)==1
p.write_text(s.replace(old,new))
