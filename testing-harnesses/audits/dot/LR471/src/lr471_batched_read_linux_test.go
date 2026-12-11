package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

type lr471Record struct {
	k   int
	e   packEntry
	loc packLoc
}

func lr471ReadPage(s *Store, page listObjectsV2Page, merge bool) ([]time.Time, int, int64, error) {
	st := s.packSnap()
	h := &packHandles{fds: &s.fds}
	defer h.close()
	rows := make([]lr471Record, 0, len(page.contents))
	for k, o := range page.contents {
		sum := o.entry.manifestSHA256
		loc, ok := st.lookup(sum)
		if !ok || loc.tier != tierHot {
			return nil, 0, 0, fmt.Errorf("fixture record not hot")
		}
		rows = append(rows, lr471Record{k, st.locEntry(sum, loc), loc})
	}
	if merge {
		slices.SortFunc(rows, func(a, b lr471Record) int {
			if a.loc.pack < b.loc.pack {
				return -1
			}
			if a.loc.pack > b.loc.pack {
				return 1
			}
			if a.e.off < b.e.off {
				return -1
			}
			if a.e.off > b.e.off {
				return 1
			}
			return 0
		})
	}
	start := func(r lr471Record) int64 { return int64(r.e.off) - r.e.recHdr() }
	stop := func(r lr471Record) int64 { return int64(r.e.off) + int64(r.e.stored) }
	const maxRead = 16 << 10
	buf := make([]byte, maxRead)
	dst := make([]byte, 2048)
	times := make([]time.Time, len(rows))
	n, total := 0, int64(0)
	for i := 0; i < len(rows); {
		r := rows[i]
		lo, hi := start(r), stop(r)
		j := i + 1
		for merge && j < len(rows) && rows[j].loc.pack == r.loc.pack && start(rows[j]) <= hi+128 && stop(rows[j])-lo <= maxRead {
			hi = max(hi, stop(rows[j]))
			j++
		}
		if hi-lo > int64(len(buf)) {
			return nil, 0, 0, fmt.Errorf("fixture record too large")
		}
		f, e := h.open(st, r.loc.pack)
		if e != nil {
			return nil, 0, 0, e
		}
		if _, e = f.ReadAt(buf[:hi-lo], lo); e != nil {
			return nil, 0, 0, e
		}
		n++
		total += hi - lo
		for _, r := range rows[i:j] {
			record := buf[start(r)-lo : stop(r)-lo]
			if !packRecordHeaderOK(record, r.e) {
				return nil, 0, 0, fmt.Errorf("header mismatch")
			}
			data, e := decodePackPayloadD(r.e.codec, record[r.e.recHdr():], r.e.logical, r.e.sha, dst, st.dictFor(r.loc.pack), false)
			if e != nil {
				return nil, 0, 0, e
			}
			man, _, e := decodeBinaryManifestCore(data, false, false)
			if e != nil {
				return nil, 0, 0, e
			}
			times[r.k] = man.CreatedAt
		}
		i = j
	}
	return times, n, total, nil
}

func TestLR471BatchedRead(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, lex := range []bool{false, true} {
		t.Run(fmt.Sprint("lex=", lex), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 3200 {
				tenant, seq := i%4, i/4
				if lex {
					tenant, seq = i/800, i%800
				}
				key := fmt.Sprintf("tenant-%d/item-%06d", tenant, seq)
				fields := map[string]string{"note": fmt.Sprintf("tenant %d", tenant)}
				body := df72Text(i+500, 1024)
				_, e = s.PutObject("b", key, body, "text/plain", fields)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			defer lr470ClusterMetadata.Store(false)
			for _, cluster := range []bool{false, true} {
				dir := t.TempDir()
				copyTreeT(t, root, dir)
				lr470ClusterMetadata.Store(cluster)
				r, e := repackStore(dir, repackOptions{MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, TargetBytes: 4 << 20, Compress: true})
				mustOK(t, e)
				if r.PacksWritten == 0 {
					t.Fatal("no repack")
				}
				st, e := OpenStore(dir)
				mustOK(t, e)
				defer st.Close()
				v, e := st.Verify(true)
				mustOK(t, e)
				if !v.OK() {
					t.Fatal("verification")
				}
				for _, q := range []struct {
					p string
					n int
				}{{"", 1000}, {"tenant-2/", 100}} {
					page, e := st.ListObjectsV2("b", q.p, "", "", q.n)
					mustOK(t, e)
					want := make([]time.Time, len(page.contents))
					h := &packHandles{fds: &st.fds}
					for i, r := range page.contents {
						want[i], e = st.manifestCreatedAt(r.entry, h)
						mustOK(t, e)
					}
					h.close()
					for pair := range 9 {
						for slot := range 2 {
							merge := (pair+slot)%2 == 1
							st.fds.purge()
							var a, b runtime.MemStats
							runtime.ReadMemStats(&a)
							start := time.Now()
							times, n, nb, e := lr471ReadPage(st, page, merge)
							dt := time.Since(start)
							runtime.ReadMemStats(&b)
							mustOK(t, e)
							if !slices.EqualFunc(want, times, func(a, b time.Time) bool { return a.Equal(b) }) {
								t.Fatal("timestamp replay changed")
							}
							t.Logf("LR471 lex=%t cluster=%t keys=%d merge=%t pair=%d calls=%d bytes=%d ns=%d alloc=%d", lex, cluster, q.n, merge, pair, n, nb, dt.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
						}
					}
				}
			}
		})
	}
}
