from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
one('''func copySparse(dst, src *os.File, size int64, h hash.Hash) error {
	buf := make([]byte, 1<<20)''','''func copySparse(dst, src *os.File, size int64, h hash.Hash) error {
	var scratch []byte
	return copySparseScratch(dst, src, size, h, &scratch)
}

// copySparseScratch borrows an operation-local buffer, growing only
// when there are physical bytes to read. It is never used by sync workers.
func copySparseScratch(dst, src *os.File, size int64, h hash.Hash, scratch *[]byte) error {
	const limit = 1 << 20''')
one('''			n := int(min(int64(len(buf)), hole-p))
			k, err := src.ReadAt(buf[:n], p)''','''			n := int(min(limit, hole-p))
			if len(*scratch) < n {
				*scratch = make([]byte, max(n, min(limit, len(*scratch)*2)))
			}
			buf := (*scratch)[:n]
			k, err := src.ReadAt(buf, p)''')
one('''type durableBatch struct {
	files []*os.File''','''type durableBatch struct {
	scratch []byte
	files []*os.File''')
one('copySparse(out, in, fi.Size(), h); err != nil','copySparseScratch(out, in, fi.Size(), h, &batch.scratch); err != nil')
one('base.link(r, sp, dp)','base.link(r, sp, dp, &batch.scratch)')
one('func (b *backupBase) link(rel, src, dst string)','func (b *backupBase) link(rel, src, dst string, scratch *[]byte)')
one('if err := copySparse(nil, f, l.size, h); err != nil','if err := copySparseScratch(nil, f, l.size, h, scratch); err != nil')
one('i < done && restoreHas(to, l)','i < done && restoreHas(to, l, &batch.scratch)')
one('func restoreHas(to string, l backupInventoryLine) bool','func restoreHas(to string, l backupInventoryLine, scratch *[]byte) bool')
one('if copySparse(nil, f, l.size, h) != nil','if copySparseScratch(nil, f, l.size, h, scratch) != nil')
b.write_text(s)
