from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
m='''func (r *packRunReader) read(sums [][32]byte, locs []packLoc) (out [][]byte, errs []error) {
	n := len(locs)'''
assert s.count(m)==1
s=s.replace(m,'''func (r *packRunReader) read(sums [][32]byte, locs []packLoc) ([][]byte, []error) {
	return r.readBoundedGap(sums,locs,0)
}
func (r *packRunReader) readBoundedGap(sums [][32]byte, locs []packLoc, maxGap int64) (out [][]byte, errs []error) {
	n := len(locs)''')
m='''	if n == 0 {
		return out, errs
	}
	first, last := locs[0], locs[n-1]'''
assert s.count(m)==1
s=s.replace(m,'''	if n == 0 {
		return out, errs
	}
	if maxGap!=0 && (maxGap<0 || maxGap>512 || n>packRunMaxRecords || len(sums)!=n) {
		return failAll(errors.New("pack: invalid bounded-gap record interval"))
	}
	first, last := locs[0], locs[n-1]''')
m='''if locs[k].pack != first.pack || int64(locs[k].off)-rh != int64(locs[k-1].off)+int64(locs[k-1].stored) {'''
assert s.count(m)==1
s=s.replace(m,'''gap := int64(locs[k].off)-rh-(int64(locs[k-1].off)+int64(locs[k-1].stored))
		if locs[k].pack != first.pack || gap<0 || gap>maxGap {''')
m='''	size := int64(last.off) + int64(last.stored) - start
	f, err := r.file(first.pack)'''
assert s.count(m)==1
s=s.replace(m,'''	size := int64(last.off) + int64(last.stored) - start
	if maxGap!=0 && (start<0 || size<=0 || size>256<<10) {
		return failAll(errors.New("pack: bounded-gap span exceeds limit"))
	}
	f, err := r.file(first.pack)''')
b.write_text(s)
