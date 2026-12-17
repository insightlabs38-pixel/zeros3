from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func hashBoundedFile(path string, limit int64) (sum [32]byte, n int64, err error) {"
s=once(s,q,q+"""
	return hashBoundedFileScratchMA4840(path, limit, nil)
}

func hashBoundedFileScratchMA4840(path string, limit int64, scratch []byte) (sum [32]byte, n int64, err error) {""")
s=once(s,"""	n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), make([]byte, 256<<10))""","""	if scratch == nil {
		scratch = make([]byte, 256<<10)
	}
	n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), scratch)""")
s=once(s,"""	checked := map[[32]byte]bool{} // pages this scan already re-read with their digest
	for _, e := range ents {""","""	checked := map[[32]byte]bool{} // pages this scan already re-read with their digest
	var scratch []byte
	var useScratch *[]byte
	if reuseSnapshotScratchMA4840 {
		useScratch = &scratch
	}
	for _, e := range ents {""")
s=once(s,"full == nil || full(id), notePage, checked)","full == nil || full(id), notePage, checked, useScratch)")
s=once(s,"full bool, notePage func([32]byte), checked map[[32]byte]bool) (e snapshotCatalogEntry,","full bool, notePage func([32]byte), checked map[[32]byte]bool, scratch *[]byte) (e snapshotCatalogEntry,")
s=once(s,"""		frame, _, err := hashBoundedFile(path, limit)""","""		var buf []byte
		if scratch != nil {
			if *scratch == nil {
				*scratch = make([]byte, 256<<10)
			}
			buf = *scratch
		}
		frame, _, err := hashBoundedFileScratchMA4840(path, limit, buf)""")
s=once(s,"s.snapshotPagesIntact(m, notePage, checked)","s.snapshotPagesIntact(m, notePage, checked, buf)")
s=once(s,"checked map[[32]byte]bool) bool {\n\tif m.pages == nil","checked map[[32]byte]bool, scratch []byte) bool {\n\tif m.pages == nil")
s=once(s,"""	buf := make([]byte, metaPageLimit+1)
	for _, sum := range m.pages {""","""	var buf []byte
	if scratch != nil {
		buf = scratch[:metaPageLimit+1]
	} else {
		buf = make([]byte, metaPageLimit+1)
	}
	for _, sum := range m.pages {""")
s=once(s,"s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil)","s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil)")
s+="\nvar reuseSnapshotScratchMA4840 bool\n"
b.write_text(s)
