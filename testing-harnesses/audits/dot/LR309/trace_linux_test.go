package main

import (
	"testing"
)

func lr309Trace(t *testing.T, s *Store, requests []lr306Query) (queries, multi, pairs, within4, within64, same, missing int) {
	t.Helper()
	objs, _ := s.snapshotNamespace()
	cache := make(map[string]*objectEntry, len(objs))
	for _, o := range objs {
		if o.bucket == "source" {
			cache[o.key] = o.entry
		}
	}
	st := s.packSnap()
	for _, q := range requests {
		entry := cache[q.name]
		if entry == nil {
			t.Fatalf("trace lost current object %q", q.name)
		}
		manLoc, ok := st.lookup(entry.manifestSHA256)
		if !ok {
			missing++
			continue
		}
		m, _, e := s.readManifestSHA(entry.manifestUUID, entry.manifestSHA256)
		mustOK(t, e)
		queries++
		unique := map[int32]bool{manLoc.pack: true}
		var at int64
		for _, c := range m.Chunks {
			end := at + c.Length
			if at <= q.r.end && end > q.r.start {
				sum, e := decodeHexSHA256(c.SHA256)
				mustOK(t, e)
				d, ok := st.lookup(sum)
				if !ok {
					missing++
					at = end
					continue
				}
				unique[d.pack] = true
				pairs++
				if d.pack == manLoc.pack {
					same++
					a, b := d.off, manLoc.off
					gap := max(a, b) - min(a, b)
					if gap <= 4<<10 {
						within4++
					}
					if gap <= 64<<10 {
						within64++
					}
				}
			}
			at = end
		}
		if len(unique) > 1 {
			multi++
		}
	}
	return
}

func lr309Receipt(t *testing.T, s *Store, requests []lr306Query, arm, family string) {
	t.Helper()
	q, m, p, w4, w64, same, missing := lr309Trace(t, s, requests)
	if q < 32 || p < q || missing > len(requests)/50 {
		t.Fatalf("unrepresentative physical projection q=%d pairs=%d missing=%d", q, p, missing)
	}
	t.Logf("LR309 trace family=%s arm=%s queries=%d multiPack=%d pairs=%d samePack=%d within4KiB=%d within64KiB=%d missing=%d", family, arm, q, m, p, same, w4, w64, missing)
}
