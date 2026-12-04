package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

func TestMA30NativeBoundaries(t *testing.T) {
	for _, c := range ma30Cases {
		t.Run(c.name, func(t *testing.T) {
			s, m, p := ma30Store(t, c)
			last := int64(len(p)) - 1
			var ranges []byteRange
			switch c.name {
			case "SQLiteShape", "SQLiteField":
				for _, at := range []int64{4096, 5 * 4096, 64 * 4096, 126 * 4096, 129 * 4096} {
					ranges = append(ranges, byteRange{at - 3, at + 16}, byteRange{at, at + 3})
				}
			case "CARv1", "CARv2":
				start := int64(0)
				end := last + 1
				if c.name == "CARv2" {
					at := carV2PragmaLen + 16
					start = int64(binary.LittleEndian.Uint64(p[at:]))
					end = start + int64(binary.LittleEndian.Uint64(p[at+8:]))
					ranges = append(ranges, byteRange{end - 8, end + 24}, byteRange{end + 3, end + 89})
				}
				h, n := binary.Uvarint(p[start:])
				at := start + int64(n) + int64(h)
				for i := 0; at < end && i < 8192; i++ {
					if i == 0 || i == 1 || i == 127 || i == 128 || i == 4095 || i == 4096 || i == 7900 || i == 8191 {
						ranges = append(ranges, byteRange{at - 3, at + 8}, byteRange{at + 1, at + 100}, byteRange{at + 48, at + 138})
					}
					length, w := binary.Uvarint(p[at:])
					if w <= 0 {
						t.Fatal("fixture section", i)
					}
					at += int64(w) + int64(length)
				}
				if at != end {
					t.Fatal("fixture section coverage", c.name, at, end)
				}
			default:
				for _, at := range []int64{512, 4096, 289280, 41106944} {
					ranges = append(ranges, byteRange{at - 3, at + 257})
				}
			}
			for _, r := range ranges {
				if r.end > last {
					t.Fatal(c.name, r)
				}
				if e := ma30Read(s, m, r, p); e != nil {
					t.Fatal(c.name, r, e)
				}
			}
			t.Logf("MA30BOUNDARY %s %d", c.name, len(ranges))
		})
	}
}

func ma30Adjacent(t *testing.T, s *Store, n int) []repPrefetchEnt {
	t.Helper()
	var rows []repPrefetchEnt
	for id, l := range s.packSnap().primaries() {
		if l.logical > 64 {
			rows = append(rows, repPrefetchEnt{*id, l})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i].loc, rows[j].loc
		if a.pack != b.pack {
			return a.pack < b.pack
		}
		return a.off < b.off
	})
	for i := 0; i+n <= len(rows); i++ {
		j := i + 1
		for ; j < i+n; j++ {
			a, b := rows[j-1].loc, rows[j].loc
			if a.pack != b.pack || int64(a.off)+int64(a.stored) != int64(b.off)-packRecordHeaderSize {
				break
			}
		}
		if j == i+n {
			return rows[i:j]
		}
		i = j - 1
	}
	t.Fatalf("no native run of length %d", n)
	return nil
}

func TestMA30PackedBorrowLifetime(t *testing.T) {
	s, _, _ := ma30Store(t, ma30Cases[1])
	run := ma30Adjacent(t, s, 4)
	src := s.newRepSource(nil, nil)
	defer src.close()
	proofs := make([][32]byte, len(run))
	for i, r := range run {
		d, e := s.casRead(r.sum)
		if e != nil || len(d) < 28 {
			t.Fatal(e)
		}
		proofs[i] = sha256.Sum256(d[3:28])
	}
	read := func(i int) {
		var out [25]byte
		n, e := src.ReadAt(run[i].sum, out[:], 3)
		if n != len(out) || e != nil || sha256.Sum256(out[:]) != proofs[i] {
			t.Fatal(i, n, e)
		}
	}
	for i := 0; i < 9; i++ {
		read(0)
		read(0)
		if i%2 == 0 {
			src.Prefetch([][32]byte{run[1].sum, run[2].sum, run[3].sum})
		} else {
			read(1)
			read(2)
		}
		read(0)
		read(3)
		read(1)
		src.refresh()
	}
}

func TestMA30PrefetchAccounting(t *testing.T) {
	s, _, _ := ma30Store(t, ma30Cases[1])
	run := ma30Adjacent(t, s, 4)
	src := s.newRepSource(nil, nil)
	defer src.close()
	for i := 0; i < 7; i++ {
		src.prefetchEnts(run)
		n := 0
		for id, p := range src.pre {
			if sha256.Sum256(p) != id {
				t.Fatal("unknown verified bytes")
			}
			n += len(p)
		}
		if n <= 0 || n != src.preB {
			t.Fatalf("retained %d versus charged %d", n, src.preB)
		}
	}
	t.Logf("MA30PREFETCH repetitions=7 physicalChunks=%d logicalBytes=%d charged=%d", src.stats.Chunks, src.stats.LogicalBytes, src.preB)
}

func TestMA30SignedRanges(t *testing.T) {
	for _, c := range ma30Cases {
		t.Run(c.name, func(t *testing.T) {
			s, _, p := ma30Store(t, c)
			handler, signer := newTestServerAndSignerFor(t, s)
			server := httptest.NewServer(handler)
			before := s.rep.rangeReads.Load()
			for _, r := range ma30Ranges(c, p)[:4] {
				header := fmt.Sprintf("bytes=%d-%d", r.start, r.end)
				resp := doSignedRequest(t, server.Client(), server.URL, signer, http.MethodGet, "/b/"+c.key, nil, map[string]string{"Range": header})
				b, e := io.ReadAll(resp.Body)
				resp.Body.Close()
				if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(b, p[r.start:r.end+1]) {
					server.Close()
					t.Fatal(c.name, r, resp.Status, e)
				}
				t.Logf("MA30SIGNED %s %s %x", c.name, header, sha256.Sum256(b))
			}
			server.Close()
			if s.rep.rangeReads.Load()-before != 4 {
				t.Fatal("not served by representation", c.name)
			}
		})
	}
}
