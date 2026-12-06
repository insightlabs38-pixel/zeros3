package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestMA143RemoteStageSource(t *testing.T) {
	r := newDF22Remote(t)
	dir, bodies := df22Store(t, 8, 1200000)
	df22Init(t, dir, r, "stores/ma143-carry")
	s, e := OpenStore(dir)
	mustOK(t, e)
	opt := DefaultRemoteOffloadOptions()
	opt.Apply, opt.BundleBelow, opt.BundleTarget = true, 2<<20, 5<<20
	report, e := s.remoteOffload(opt)
	mustOK(t, e)
	if report.Packs < 2 {
		t.Fatal("missing remote sources", report.Packs)
	}
	mustOK(t, s.Close())
	s, e = OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	var batch []compactCandidate
	seen := map[[32]byte]bool{}
	for _, p := range s.packSnap().packs {
		if p.open || p.tier != tierCold || remoteBodyAt(p.path) == nil {
			continue
		}
		_, rows, e := loadPackFile(p.path)
		mustOK(t, e)
		for _, row := range rows {
			if !seen[row.sha] && !isPackDict(row.codec) {
				batch = append(batch, compactCandidate{sum: row.sha, size: int64(row.logical)})
				seen[row.sha] = true
			}
		}
	}
	if len(batch) < 80 {
		t.Fatal("short real remote fixture", len(batch))
	}
	read := s.casRead
	with := func(sum [32]byte, h *packHandles) ([]byte, error) { return s.casReadH(sum, nil, h) }
	skip := func(_ compactCandidate, e error) error { return e }
	var ids []string
	for _, useHandles := range []bool{false, true} {
		b := open139(t)
		if useHandles {
			e = s.stageRecordsParallelH(b, batch, read, with, skip, nil, 2, nil)
		} else {
			e = s.stageRecordsParallel(b, batch, read, skip, nil, 2, nil)
		}
		mustOK(t, e)
		path, rows, e := b.Finish()
		mustOK(t, e)
		if len(rows) != len(batch) {
			t.Fatal("remote source count changed", len(rows))
		}
		n := 0
		info, _, e := verifyPackFileWhile(path, func(entry packEntry, data, _ []byte) bool {
			if n >= len(batch) || entry.sha != batch[n].sum || sha256.Sum256(data) != entry.sha {
				t.Fatal("remote read reordered or rejected data", n)
			}
			n++
			return true
		})
		mustOK(t, e)
		if n != len(batch) {
			t.Fatal("reopen lost records", n)
		}
		ids = append(ids, info.id)
	}
	if ids[0] != ids[1] {
		t.Fatal("remote split paths changed pack identities", ids)
	}
	df22ReadAll(t, s, bodies)
	fmt.Printf("REMOTE143\t%d\t%d\t%s\n", report.Packs, len(batch), ids[1])
}
