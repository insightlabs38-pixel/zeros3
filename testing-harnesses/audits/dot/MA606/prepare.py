from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
key='''func (s *Store) checkChunksParallel(tbl *digestTable, deep bool) []chunkFailure {
	n := tbl.len()'''
out='''func (s *Store) checkChunksParallel(tbl *digestTable, deep bool) []chunkFailure {
	n := tbl.len()
	if !deep && n >= 128 && testHook == nil && len(s.packSnap().levels) > 0 {
		return s.checkShallowPackedRows(tbl)
	}'''
assert s.count(key)==1
s=s.replace(key,out)
k='''func (h *packHandles) proofWindowLoad('''
helper='''// checkShallowPackedRows checks the same exact locator membership and length
// on immutable batches. A successful slot is used only while its snapshot
// is still the current one; everything else takes the original scalar path.
func (s *Store) checkShallowPackedRows(tbl *digestTable) []chunkFailure {
	n := tbl.len()
	var mu sync.Mutex
	var bad []chunkFailure
	parallelFor((n+locBatch-1)/locBatch, maintWorkers(), 256/locBatch, func(batch int) {
		lo, hi := batch*locBatch, min(n, (batch+1)*locBatch)
		st := s.packSnap()
		var found [locBatch]*locRec
		st.bestMany(tbl.keys[lo:hi], found[:hi-lo])
		for i := lo; i < hi; i++ {
			if r := found[i-lo]; r != nil && int64(r.logical()) == tbl.lens[i] && s.packSnap() == st {
				continue
			}
			if kind, detail := s.checkChunk(tbl.keys[i], tbl.lens[i], false, nil); kind != "" {
				mu.Lock()
				bad = append(bad, chunkFailure{uint32(i), kind, detail})
				mu.Unlock()
			}
		}
	})
	slices.SortFunc(bad, func(a, b chunkFailure) int { return cmp.Compare(a.idx, b.idx) })
	return bad
}

'''
assert s.count(k)==1
b.write_text(s.replace(k,helper+k))
