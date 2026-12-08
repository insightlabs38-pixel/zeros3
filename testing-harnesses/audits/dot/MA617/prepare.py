import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='9b774d0e1465565e78b5880bcd1f0ec6a31354227e4cb375aaeea4145a72f780'
s=s.decode()
a=s.index('	type auditWorker struct {',s.index('func (s *Store) graphMark('))
b=s.index(chr(10)+chr(9)+"rep.GraphReads += len(aud)",a)
old=s[a:b]
assert 's.analyzeManifestScan611' in old and '_, scope' not in old
new="""	type auditWorker struct {
		pack packHandles
		buf  []byte
	}
	read := func(w *auditWorker, k int) {
		aud[k].v = s.analyzeManifestScan611(aud[k].id, aud[k].sha, &w.pack, &w.buf)
	}
	if s.rotationMayReusePacked617(len(aud), func(k int) *[32]byte { return &aud[k].sha }) {
		type packedWorker617 struct {
			auditWorker
			record packDataScratch165
		}
		parallelForState(len(aud), maintWorkers(), 64, func() *packedWorker617 {
			w := &packedWorker617{}
			w.record.limit = 4096
			w.pack.data165 = &w.record
			return w
		}, func(w *packedWorker617) { w.pack.close() },
			func(w *packedWorker617, k int) { read(&w.auditWorker, k) })
	} else {
		parallelForState(len(aud), maintWorkers(), 64, func() *auditWorker { return &auditWorker{} },
			func(w *auditWorker) { w.pack.close() }, read)
	}"""
s=s[:a]+new+s[b:]
a=s.index('func graphAudit(')
s=s[:a]+"""// rotationMayReusePacked617 only selects scratch ownership. Each manifest
// takes the unchanged fresh physical/identity path regardless of this sample.
func (s *Store) rotationMayReusePacked617(n int, key func(int) *[32]byte) bool {
	if n < 256 {
		return false
	}
	st := s.packSnap()
	if len(st.levels) == 0 {
		return false
	}
	hits := 0
	for j := range 8 {
		r := st.best(key(j*n/8))
		if r != nil && r.tier() == tierHot && !st.packs[r.packIdx()].open {
			hits++
		}
	}
	return hits >= 7
}

"""+s[a:]
pathlib.Path(sys.argv[2]).write_text(s)
