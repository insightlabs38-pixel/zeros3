from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4874-catalog-compose-") as d:
    f=Path(d)/"trial.go"
    prior=Path(__file__).resolve().parent.parent/"ma4868/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func hashBoundedFile(path string, limit int64) (sum [32]byte, n int64, err error) {"
s=once(s,q,q+"""
	return hashBoundedFileScratch(path, limit, nil)
}

func hashBoundedFileScratch(path string, limit int64, scratch []byte) (sum [32]byte, n int64, err error) {""")
s=once(s,"""	n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), make([]byte, 256<<10))""","""	if scratch == nil {
		scratch = make([]byte, 256<<10)
	}
	n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), scratch)""")
q="var slot **decodedCatalogPages"
s=once(s,q,"""// Neither the buffer nor the decoded pages move between scans.
	var scratch []byte
	"""+q)
s=once(s,"notePage, checked, slot)","notePage, checked, slot, &scratch)")
s=once(s,"checked map[[32]byte]bool, slot **decodedCatalogPages) (e snapshotCatalogEntry,",
       "checked map[[32]byte]bool, slot **decodedCatalogPages, scratch *[]byte) (e snapshotCatalogEntry,")
s=once(s,"""		frame, _, err := hashBoundedFile(path, limit)""","""		var buf []byte
		if scratch != nil {
			if *scratch == nil { *scratch=make([]byte,256<<10) }
			buf = *scratch
		}
		frame, _, err := hashBoundedFileScratch(path, limit, buf)""")
s=once(s,"s.snapshotPagesIntact(m, notePage, checked)","s.snapshotPagesIntact(m, notePage, checked, buf)")
s=once(s,"checked map[[32]byte]bool) bool {\n\tif m.pages == nil",
       "checked map[[32]byte]bool, scratch []byte) bool {\n\tif m.pages == nil")
s=once(s,"""	buf := make([]byte, metaPageLimit+1)
	for _, sum := range m.pages {""","""	var buf []byte
	if scratch != nil {
		buf = scratch[:metaPageLimit+1]
	} else {
		buf = make([]byte,metaPageLimit+1)
	}
	for _, sum := range m.pages {""")
s=once(s,"s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil)",
       "s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil, nil)")
b.write_text(s)
