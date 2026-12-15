from pathlib import Path
import subprocess,sys
a,b=(Path(p).resolve() for p in sys.argv[1:])
archive=Path(__file__).resolve().parent/'archive'
subprocess.run([sys.executable,'ma3116/clean.py',str(a),str(b)],cwd=archive,check=True)
s=b.read_text()
x='func (g *nsGen) findEncodedHistoryVersion(payload []byte, want string) (*historyVersionEntry,error) {'
assert s.count(x)==1
s=s.replace(x,'''// Keep the original decoder's exact error (including legacy timestamp
// diagnostics) on a malformed row. The success and ordinary miss paths
// never allocate unrelated versions.
func (g *nsGen) findEncodedHistoryVersion(payload []byte, want string) (*historyVersionEntry,error) {
	v, err := g.projectEncodedHistoryVersion(payload, want)
	if err == nil || err == errNoSuchVersion { return v, err }
	rows, err := g.decodeHistory(payload)
	if err != nil { return nil, err }
	for _, row := range rows { if row.versionID == want { return row, nil } }
	return nil, errNoSuchVersion
}

func (g *nsGen) projectEncodedHistoryVersion(payload []byte, want string) (*historyVersionEntry,error) {''')
b.write_text(s)
