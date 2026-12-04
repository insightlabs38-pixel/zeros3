package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func ma18PackIDs(n int) []packInfo {
	out := make([]packInfo, n)
	for i := range out {
		out[i] = packInfo{id: fmt.Sprintf("%064x", i), records: 3 + i%24, size: int64(4096 + i*161), tier: tier(i % 3), open: i%41 == 0}
	}
	return out
}
func ma18Usage(n int) []packUsage {
	out := make([]packUsage, n)
	for i := range out {
		h := sha256.Sum256([]byte(fmt.Sprint(i)))
		x := &out[i]
		x.idx = int32(i)
		x.tier = tier(i % 3)
		x.Tier = x.tier.String()
		x.ID = fmt.Sprintf("%064x", i)
		x.Records = 8 + int(h[2]%17)
		x.LiveRecords = int(h[0]) % x.Records
		x.DeadRecords = x.Records - x.LiveRecords
		x.Size = int64(1+h[1]%17) * 4096
		x.Reclaimable = x.Size * int64(x.DeadRecords) / int64(x.Records)
	}
	return out
}
func ma18Set(pk []packInfo, n int) ([]packUsage, map[[2]string]*retireEnt) {
	sel := make([]packUsage, n)
	r := make(map[[2]string]*retireEnt)
	for i := range sel {
		j := (i * 61) % len(pk)
		p := pk[j]
		u := packUsage{idx: int32(j)}
		u.Tier, u.tier, u.ID = p.tier.String(), p.tier, p.id
		sel[i] = u
		if i%11 != 0 {
			r[[2]string{u.Tier, u.ID}] = &retireEnt{}
		}
	}
	return sel, r
}
func ma18Sched(n int) *optSched {
	now := time.Unix(1700009650, 100)
	q := newOptSched(OptimizePolicy{}, time.Second, time.Hour, 50)
	q.now = func() time.Time { return now }
	for i := range n {
		key := optScope{Bucket: fmt.Sprintf("b-%d", i%5), Prefix: fmt.Sprintf("repo-%d/", i)}
		q.fams[key] = &optFamily{first: now.Add(-time.Duration(i%7+2) * time.Second), last: now.Add(-time.Duration(i%4) * time.Second), bytes: int64(i), since: now, sinceBytes: 1}
	}
	return q
}
func ma18Store(t testing.TB) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.packSt.Store(nil); s.Close() })
	return s
}
func ma18TmpFiles(s *Store, n int) []doomedFile {
	files := make([]doomedFile, n)
	for i := range files {
		ch := sha256.Sum256([]byte(fmt.Sprint(i)))
		files[i] = doomedFile{key: ch, path: filepath.Join(s.root, "absent", fmt.Sprintf("obj-%d", i)), size: int64(i % 521), kind: fileChunk}
	}
	return files
}
func ma18Cold(s *Store, n int) error {
	path := tierPackDir(s.root, tierCold)
	if e := os.MkdirAll(path, 0700); e != nil {
		return e
	}
	for i := range n {
		name := fmt.Sprintf("%064x", i)
		if e := os.WriteFile(filepath.Join(path, name+remoteSidecarSuffix), []byte("fixture"), 0600); e != nil {
			return e
		}
		if e := os.WriteFile(filepath.Join(path, name+packFileSuffix), []byte(remoteStubMagic), 0600); e != nil {
			return e
		}
	}
	s.remoteCollected = time.Unix(1, 0)
	return nil
}
func TestMA18Equivalence(t *testing.T) {
	for _, n := range []int{31, 127, 128, 4096} {
		pk := ma18PackIDs(n)
		pk = append(pk, packInfo{id: string(bytes.Repeat([]byte("1"), 587)), tier: tier(255)})
		st := &packState{packs: pk, gone: make([]uint64, (len(pk)+63)/64)}
		for i := 0; i < len(pk); i += 17 {
			st.gone[i/64] |= 1 << (i % 64)
		}
		for _, cap := range []int{0, 1, 4, 5, 127} {
			sel, r := ma18Set(pk, cap)
			_, rr := ma18Set(pk, cap)
			a := st.withoutPacks(maintSwapIndexesBase(st, sel, r))
			b := st.withoutPacks(maintSwapIndexesMA18(st, sel, rr))
			if !slices.Equal(a.gone, b.gone) || !reflect.DeepEqual(r, rr) {
				t.Fatal("retirement bitset", n, cap)
			}
		}
		if a, b := relayoutKeyBase(12258655, pk), relayoutKeyMA18(12258655, pk); a != b {
			t.Fatal("relayout cache key", n)
		}
		for _, budget := range []int64{0, 4000, 1 << 18, int64(n) << 20} {
			u := ma18Usage(n)
			v := slices.Clone(u)
			var a, b MaintReport
			aa, bb := selectMaintRewriteBytes(u, budget, &a), rewriteMA18(v, budget, &b)
			if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(aa, bb) || !reflect.DeepEqual(u, v) {
				t.Fatal("source admission", n, budget)
			}
		}
		s := ma18Store(t)
		s.packSt.Store(st)
		// The cache-key equality case deliberately used a noncanonical ID.
		st.packs = st.packs[:len(st.packs)-1]
		opt := tierMoveOptions{From: tierHot, To: tierWarm, All: true}
		a, ea := s.planTierMove(opt)
		b, eb := s.planTierMoveMA18(opt)
		if ea != nil || eb != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("move", n, ea, eb)
		}
		var q, r *optSched
		for _, whole := range []bool{false, true} {
			q, r = ma18Sched(min(n, 1024)), ma18Sched(min(n, 1024))
			if whole {
				q.all = &optFamily{first: q.now().Add(-time.Hour), last: q.now().Add(-time.Hour)}
				r.all = &optFamily{first: q.now().Add(-time.Hour), last: q.now().Add(-time.Hour)}
			}
			scopes, w, o, ok := q.take()
			ss, ww, oo, kk := r.takeMA18()
			if !slices.Equal(scopes, ss) || w != ww || o != oo || ok != kk || !reflect.DeepEqual(q.fams, r.fams) {
				t.Fatal("due work", n)
			}
		}
		files := ma18TmpFiles(s, n)
		var ra, rb MaintReport
		if e := s.maintUnlinkFiles(&maintEpoch{}, files, &ra); e != nil {
			t.Fatal(e)
		}
		if e := s.maintUnlinkFilesMA18(&maintEpoch{}, files, &rb); e != nil || !reflect.DeepEqual(ra, rb) {
			t.Fatal("unlink report", n, e)
		}
	}
	s := ma18Store(t)
	if e := ma18Cold(s, 32); e != nil {
		t.Fatal(e)
	}
	now := s.remoteCollected.Add(remoteGrace + time.Second)
	a, b := s.remoteCollectDue(now), s.remoteCollectDueMA18(now)
	if a || b {
		t.Fatal("fully stubbed scratch tier")
	}
	dir := tierPackDir(s.root, tierCold)
	if e := os.Remove(filepath.Join(dir, fmt.Sprintf("%064x", 0)+packFileSuffix)); e != nil {
		t.Fatal(e)
	}
	if !s.remoteCollectDue(now) || !s.remoteCollectDueMA18(now) {
		t.Fatal("ordinary local stat difference")
	}
}

var ma18Sink int

func BenchmarkMA18(b *testing.B) {
	selected := os.Getenv("MA18_VARIANT") == "candidate"
	for _, n := range []int{32, 4096} {
		pk := ma18PackIDs(n)
		st := &packState{packs: pk}
		s := ma18Store(b)
		s.packSt.Store(st)
		for _, count := range []int{4, 128} {
			sel, r := ma18Set(pk, count)
			b.Run(fmt.Sprintf("swap-%d-%d", n, count), func(b *testing.B) {
				fn := maintSwapIndexesBase
				if selected {
					fn = maintSwapIndexesMA18
				}
				b.ReportAllocs()
				for range b.N {
					ma18Sink = len(fn(st, sel, r))
				}
			})
		}
		source := ma18Usage(n)
		b.Run(fmt.Sprintf("rewrite-%d", n), func(b *testing.B) {
			m := selectMaintRewriteBytes
			if selected {
				m = rewriteMA18
			}
			copyOf := slices.Clone(source)
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				b.StopTimer()
				copy(copyOf, source)
				b.StartTimer()
				var rep MaintReport
				ma18Sink = len(m(copyOf, 2<<20, &rep))
			}
		})
		b.Run(fmt.Sprintf("key-%d", n), func(b *testing.B) {
			m := relayoutKeyBase
			if selected {
				m = relayoutKeyMA18
			}
			b.ReportAllocs()
			for range b.N {
				ma18Sink = int(m(92274615, pk)[0])
			}
		})
		b.Run(fmt.Sprintf("move-%d", n), func(b *testing.B) {
			m := s.planTierMove
			if selected {
				m = s.planTierMoveMA18
			}
			opt := tierMoveOptions{From: tierHot, To: tierWarm, All: true}
			b.ReportAllocs()
			for range b.N {
				rows, e := m(opt)
				if e != nil {
					b.Fatal(e)
				}
				ma18Sink = len(rows)
			}
		})
		b.Run(fmt.Sprintf("sched-%d", min(n, 1024)), func(b *testing.B) {
			q := ma18Sched(min(n, 1024))
			m := q.take
			if selected {
				m = q.takeMA18
			}
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				sc, _, _, _ := m()
				ma18Sink = len(sc)
				q.running = false
			}
		})
		b.Run(fmt.Sprintf("unlink-%d", n), func(b *testing.B) {
			files := ma18TmpFiles(s, n)
			m := s.maintUnlinkFiles
			if selected {
				m = s.maintUnlinkFilesMA18
			}
			ep := &maintEpoch{}
			b.ResetTimer()
			b.ReportAllocs()
			for range b.N {
				var rep MaintReport
				if e := m(ep, files, &rep); e != nil {
					b.Fatal(e)
				}
				ma18Sink = rep.ChunksDeleted
			}
		})
	}
	b.Run("remote-due-256", func(b *testing.B) {
		s := ma18Store(b)
		if e := ma18Cold(s, 256); e != nil {
			b.Fatal(e)
		}
		now := s.remoteCollected.Add(remoteGrace + time.Second)
		m := s.remoteCollectDue
		if selected {
			m = s.remoteCollectDueMA18
		}
		b.ResetTimer()
		b.ReportAllocs()
		for range b.N {
			if m(now) {
				b.Fatal("fully stubbed scratch tier")
			}
		}
	})
}
