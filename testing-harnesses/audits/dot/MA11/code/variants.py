from pathlib import Path
import sys
p=Path("zeros3.go")
s=p.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
v=sys.argv[1]
if v=="hash":
    edit("""	copy(out, prior[:reuse])
	todo := make(chan int, len(out))""","""	copy(out, prior[:reuse])
	if reuse == len(out) {
		return out, nil
	}
	scratchBytes := min(int64(1<<20), to-int64(reuse)*block)
	todo := make(chan int, len(out)-reuse)""")
    edit("""	for w := range min(runtime.GOMAXPROCS(0), 8, max(len(out)-reuse, 1)) {
		wg.Go(func() {
			buf := make([]byte, 1<<20)""","""	for w := range min(runtime.GOMAXPROCS(0), 8, len(out)-reuse) {
		wg.Go(func() {
			buf := make([]byte, scratchBytes)""")
elif v=="archtime":
    edit('return p.ArchivedAt.UnmarshalJSON(append(append([]byte{\'"\'}, val...), \'"\')) == nil',
         'return p.ArchivedAt.UnmarshalText(val) == nil')
elif v=="prune":
    edit("""		kept := make([]*historyVersionEntry, 0, len(old))
		for _, h := range old {
			if drop[h.versionID] {
				removed++
				continue
			}
			kept = append(kept, h)
		}
		if len(kept) != len(old) {""","""		var kept []*historyVersionEntry
		for i, h := range old {
			if drop[h.versionID] {
				if kept == nil {
					kept = append(make([]*historyVersionEntry, 0, len(old)-1), old[:i]...)
				}
				removed++
				continue
			}
			if kept != nil {
				kept = append(kept, h)
			}
		}
		if kept != nil {""")
elif v=="commitkey":
    a="""	if p == nil {
		return nil, nil
	}
	sum, err := decodeHexSHA256(p.ManifestSHA256)
	if err != nil {
		return nil, err
	}
	ck := nsKey(bucket, key)
	if !ok {"""
    b="""	if p == nil {
		return nil, nil
	}
	return s.histPrepareCK(nsKey(bucket, key), p, prior, ok)
}

func (s *Store) histPrepareCK(ck string, p *journalArchivedVersionPayload, prior []*historyVersionEntry, ok bool) (*histPending, error) {
	if p == nil {
		return nil, nil
	}
	sum, err := decodeHexSHA256(p.ManifestSHA256)
	if err != nil {
		return nil, err
	}
	if !ok {"""
    edit(a,b)
    edit("""		r       *rootCommitReq
		hist    *histPending
		existed bool""","""		r       *rootCommitReq
		hist    *histPending
		ck      string
		existed bool""")
    edit("""			key := viewKey{r.bucket, r.key}
			cur, planned := view[key]""","""			key := viewKey{r.bucket, r.key}
			ck := nsKey(r.bucket, r.key)
			cur, planned := view[key]""")
    edit("cur, err = s.objFind(r.bucket, r.key)", "cur, err = s.objFindCK(ck)")
    edit("""			ck := nsKey(r.bucket, r.key)
			prior, seen := histView[ck]
			hist, err := s.histPrepare(r.bucket, r.key, prev, prior, seen)""","""			prior, seen := histView[ck]
			hist, err := s.histPrepareCK(ck, prev, prior, seen)""")
    assert s.count("item{r, hist, exists}")==2
    s=s.replace("item{r, hist, exists}","item{r, hist, ck, exists}")
    edit("s.objSet(r.bucket, r.key, r.entry, it.existed)", "s.objSetCK(r.bucket, it.ck, r.entry, it.existed)")
else: raise ValueError(v)
p.write_text(s)
