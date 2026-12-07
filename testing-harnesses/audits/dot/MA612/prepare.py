import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='4f6eedd2894e25422020523b863e91024182d88e646538e6b590d76ccccb9131'
s=s.decode()
# Only change scheduling; no early return or alternative proof provider.
old="""	parallelForState(len(aud), maintWorkers(), 64, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, k int) { aud[k].v = s.analyzeManifest(aud[k].id, aud[k].sha, h) })"""
new="""	order612 := s.graphRotationReadOrder612(len(aud), func(k int) *[32]byte { return &aud[k].sha })
	parallelForState(len(aud), maintWorkers(), 64, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, k int) {
			if order612 != nil {
				k = int(order612[k].row)
			}
			aud[k].v = s.analyzeManifest(aud[k].id, aud[k].sha, h)
		})"""
assert s.count(old)==1
s=s.replace(old,new)
place=s.index('func graphAudit(')
insert="""type graphReadJob612 struct {
	pack uint32
	row  uint32
}

// Captured positions are ordering hints only. The real file/identity checks
// still run for each original row and their results are merged in original order.
func (s *Store) graphRotationReadOrder612(n int, digest func(int) *[32]byte) []graphReadJob612 {
	if n < 256 || uint64(n) > math.MaxUint32 {
		return nil
	}
	st := s.packSnap()
	if len(st.packs) <= packHandleSlots || len(st.levels) == 0 {
		return nil
	}
	local := func(r *locRec) bool {
		return r != nil && r.tier() == tierHot && !st.packs[r.packIdx()].open
	}
	sampled := 0
	for j := range 16 {
		if local(st.best(digest(j*n/16))) {
			sampled++
		}
	}
	if sampled < 14 {
		return nil
	}
	order := make([]graphReadJob612, n)
	var keys [locBatch]*[32]byte
	var found [locBatch]*locRec
	for from := 0; from < n; from += locBatch {
		take := min(n-from, locBatch)
		for k := range take {
			keys[k] = digest(from+k)
		}
		st.bestManyPtrs281(keys[:take], found[:take])
		for k, r := range found[:take] {
			// Avoid changing scheduling whenever any job could take a
			// different path, including an active or remote-backed pack.
			if !local(r) {
				return nil
			}
			order[from+k] = graphReadJob612{r.packIdx(), uint32(from+k)}
		}
	}
	slices.SortFunc(order, func(a,b graphReadJob612) int {
		return cmp.Or(cmp.Compare(a.pack,b.pack),cmp.Compare(a.row,b.row))
	})
	return order
}

"""
s=s[:place]+insert+s[place:]
pathlib.Path(sys.argv[2]).write_text(s)
