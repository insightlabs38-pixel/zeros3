"""Pass existing version records to the memo without skipping cold-root signaling."""
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
replace('''		shas := make([][32]byte, 0, len(res.Versions))
		for _, v := range res.Versions {
			shas = append(shas, v.manSHA)
		}
		s.markMemoForget(shas)''','''		s.markMemoForget(res.Versions)''')
replace('''			for _, sha := range shas {
				if loc, ok := st.lookup(sha); ok && st.packs[loc.pack].tier == tierCold {''','''			for i := range res.Versions {
				if loc, ok := st.lookup(res.Versions[i].manSHA); ok && st.packs[loc.pack].tier == tierCold {''')
i=s.index('func (s *Store) markMemoForget(')
j=s.index('// ---- the incremental live graph',i)
t=s[i:j]
for a,b in [('shas [][32]byte','versions []historyPruneVersion'),('len(shas)','len(versions)'),('for _, sha := range shas {','for i := range versions {\n\t\t\tsha := versions[i].manSHA')]:
    assert t.count(a)==1,a
    t=t.replace(a,b)
p.write_text(s[:i]+t+s[j:])
