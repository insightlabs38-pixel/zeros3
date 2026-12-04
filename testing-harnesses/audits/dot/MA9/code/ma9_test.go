//go:build linux

package main

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma9Journal(x testing.TB, n, payload int, varied bool) ([]byte, int64) {
	x.Helper()
	p := filepath.Join(x.TempDir(), "journal.log")
	j, a, e := openJournal(p, false, nil)
	if a != nil || e != nil {
		x.Fatalf("open: %v %v", a, e)
	}
	rows := make([]journalFrameIn, n)
	var middle int64
	for i := range rows {
		s := payload
		if varied {
			s += i % 17
		}
		rows[i] = journalFrameIn{recordTypeCreateBucket, bytes.Repeat([]byte{byte(i)}, s)}
		if i < n/2 {
			middle += int64(journalHeaderSize + s + 4)
		}
	}
	if len(rows) > 0 {
		if first, e := j.appendFrames(rows); first != 1 || e != nil {
			x.Fatalf("append: %d %v", first, e)
		}
	}
	if e := j.close(); e != nil {
		x.Fatal(e)
	}
	all, e := os.ReadFile(p)
	if e != nil {
		x.Fatal(e)
	}
	return all, middle
}

func TestMA9ReplayModes(t *testing.T) {
	for _, s := range []struct {
		n, p int
		vary bool
	}{{0, 30, false}, {19, 40, true}, {523, 4097, true}, {3, 1100000, false}} {
		data, mid := ma9Journal(t, s.n, s.p, s.vary)
		for _, start := range []int64{0, mid, int64(len(data))} {
			previous := uint64(0)
			if start != 0 && start == mid {
				previous = uint64(s.n / 2)
			}
			if start == int64(len(data)) {
				previous = uint64(s.n)
			}
			for _, keep := range []bool{false, true} {
				var held []journalRecord
				var count uint64
				r := bytes.NewReader(data)
				sc, ae, e := scanJournalRange(r, start, int64(len(data)), previous, keep, func(rec journalRecord) error {
					i := int(rec.seq - 1)
					got := s.p
					if s.vary {
						got += i % 17
					}
					if rec.seq != previous+count+1 || rec.recType != recordTypeCreateBucket || len(rec.payload) != got ||
						!bytes.Equal(rec.payload, bytes.Repeat([]byte{byte(i)}, got)) {
						return errors.New("replay record mismatch")
					}
					count++
					if keep {
						held = append(held, rec)
					} else if len(rec.payload) > 0 {
						// A non-retaining client can append to its borrowed payload,
						// but the scanner itself must still see the next frame unmodified.
						ext := append(rec.payload, 0)
						if ext[len(ext)-1] != 0 {
							return errors.New("append failed")
						}
					}
					return nil
				})
				if sc.ValidEnd != int64(len(data)) || sc.LastSeq != uint64(s.n) || sc.Frames != int(uint64(s.n)-previous) ||
					int(count) != sc.Frames || sc.Damage != nil || ae != nil || e != nil {
					t.Fatalf("shape %v start %d keep %t: %+v %v %v count %d", s, start, keep, sc, ae, e, count)
				}
				for _, rec := range held {
					if rec.payload[0] != byte(rec.seq-1) {
						t.Fatal("retained callback payload changed")
					}
				}
			}
		}
	}
}

func BenchmarkMA9Replay(b *testing.B) {
	for _, s := range []struct {
		name string
		n, p int
		vary bool
	}{
		{"empty", 0, 26, false}, {"tiny", 3, 26, true}, {"8k_small", 8192, 88, true}, {"3_large", 3, 1100000, false},
	} {
		b.Run(s.name, func(b *testing.B) {
			data, _ := ma9Journal(b, s.n, s.p, s.vary)
			rd := bytes.NewReader(data)
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for range b.N {
				sc, ae, e := scanJournalRange(rd, 0, int64(len(data)), 0, false, nil)
				if sc.Frames != s.n || sc.Damage != nil || ae != nil || e != nil {
					b.Fatal(sc, ae, e)
				}
			}
		})
	}
}

func BenchmarkMA9SharedOpen(b *testing.B) {
	dir := b.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		b.Fatal(e)
	}
	if e := s.CreateBucket("audit-ma9"); e != nil {
		b.Fatal(e)
	}
	if e := s.Close(); e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		x, e := OpenStoreShared(dir)
		if e != nil {
			b.Fatal(e)
		}
		if e := x.Close(); e != nil {
			b.Fatal(e)
		}
	}
}

func ma9Page(t testing.TB, width int) ([][]byte, []string, nsPage) {
	t.Helper()
	p := strings.Repeat("tree/assets/distribution/", width)
	keys := make([]string, 112)
	for i := range keys {
		keys[i] = fmt.Sprintf("audit-ma9\x00%s%04d/data.json", p, i*2)
	}
	raw := b3PageOf(t, keys, b3ObjPayload)
	lo, hi := []byte(keys[0]), []byte("audit-ma9\x00z")
	if e := nsValidatePage(raw, lo, hi); e != nil {
		t.Fatal(e)
	}
	parsed, e := nsParsePage(raw)
	if e != nil {
		t.Fatal(e)
	}
	return [][]byte{raw, lo, hi}, keys, parsed
}

func TestMA9NativePageLookup(t *testing.T) {
	for _, width := range []int{0, 3, 24, 40} {
		_, ks, p := ma9Page(t, width)
		for i, k := range ks {
			b, found, e := p.find(k)
			if e != nil || !found || !bytes.Equal(b, b3ObjPayload(i)) {
				t.Fatalf("lookup %d: %t %v", i, found, e)
			}
			// Canonically shaped prefix retaining a trailing slash path.
			_, found, e = p.find(k + "/")
			if e != nil || found {
				t.Fatalf("nonexistent %d: %t %v", i, found, e)
			}
		}
	}
	r := rand.New(rand.NewPCG(20, 91))
	for i := range 8400 {
		a, b := make([]byte, r.IntN(300)), make([]byte, r.IntN(300))
		for j := range a {
			a[j] = byte(r.Uint32())
		}
		for j := range b {
			b[j] = byte(r.Uint32())
		}
		if i%3 == 0 {
			copy(b, a)
		}
		if c, d := nsCmpBS(a, string(b)), strings.Compare(string(a), string(b)); c != d {
			t.Fatalf("compare %d %d", c, d)
		}
	}
}

func BenchmarkMA9Page(b *testing.B) {
	for _, w := range []int{0, 3, 24} {
		raw, ks, p := ma9Page(b, w)
		b.Run(fmt.Sprintf("find-prefix-%d", w), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				_, found, e := p.find(ks[i%len(ks)])
				if e != nil || !found {
					b.Fatal(e)
				}
			}
		})
		b.Run(fmt.Sprintf("validate-prefix-%d", w), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				if e := nsValidatePage(raw[0], raw[1], raw[2]); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
