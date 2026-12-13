from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b,n=1):
    assert s.count(a)==n,(a,s.count(a))
    return s.replace(a,b)
s=edit(s,'''func hashBoundedFile(path string, limit int64) (sum [32]byte, n int64, err error) {
	f, err := os.Open(path)''','''func hashBoundedFile(path string, limit int64) ([32]byte, int64, error) {
	return hashBoundedFileInto(path, limit, nil)
}

func hashBoundedFileInto(path string, limit int64, buf []byte) (sum [32]byte, n int64, err error) {
	f, err := os.Open(path)''')
s=edit(s,'''n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), make([]byte, 256<<10))''','''if len(buf) == 0 {
		buf = make([]byte, 256<<10)
	}
	n, err = io.CopyBuffer(h, io.LimitReader(f, limit+1), buf)''')
s=edit(s,'// scanSnapshotCatalog is scanSnapshots','''// snapshotCatalogProof owns scratch only for a single read/scan. Reuse the
// buffer, not the proof of a page, across independent scans.
type snapshotCatalogProof struct {
	checked map[[32]byte]bool
	scratch []byte
}

func (p *snapshotCatalogProof) buffer() []byte {
	if p.scratch == nil {
		p.scratch = make([]byte, 256<<10)
	}
	return p.scratch
}

// scanSnapshotCatalog is scanSnapshots''')
a=s.index('func (s *Store) scanSnapshotCatalog(')
b=s.index('// hashFileInto is the SHA-256',a)
part=s[a:b]
part=edit(part,'checked := map[[32]byte]bool{} // pages this scan already re-read with their digest','proof := &snapshotCatalogProof{checked: map[[32]byte]bool{}}')
part=edit(part,'notePage, checked)','notePage, proof)',2)
part=edit(part,'notePage func([32]byte), checked map[[32]byte]bool','notePage func([32]byte), proof *snapshotCatalogProof',2)
part=edit(part,'frame, _, err := hashBoundedFile(path, limit)','''if proof == nil {
			proof = &snapshotCatalogProof{}
		}
		frame, _, err := hashBoundedFileInto(path, limit, proof.buffer())''')
part=edit(part,'// checked, when not nil, holds pages the same scan already re-read and is extended.','// proof.checked, when not nil, holds pages already re-read in this scan and is extended.')
part=edit(part,'''	buf := make([]byte, metaPageLimit+1)
	for _, sum := range m.pages {
		if !checked[sum] {
			got, err := hashFileInto(filepath.Join(dir, hex.EncodeToString(sum[:])), buf)''','''	for _, sum := range m.pages {
		if !proof.checked[sum] {
			got, err := hashFileInto(filepath.Join(dir, hex.EncodeToString(sum[:])), proof.buffer()[:metaPageLimit+1])''')
part=edit(part,'''		if checked != nil {
				checked[sum] = true''','''		if proof.checked != nil {
				proof.checked[sum] = true''')
s=s[:a]+part+s[b:]
Path(sys.argv[2]).write_text(s)
