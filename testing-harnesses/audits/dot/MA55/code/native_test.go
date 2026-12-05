package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"
)

func ma55Retired(n int) []uint32 {
	out := make([]uint32, n)
	for i := range out {
		out[i] = uint32(2*i + 1)
	}
	return out
}
func ma55Tomb(t testing.TB, n int) (string, authSimilarityStageReport) {
	t.Helper()
	dir := t.TempDir()
	r := authSimilarityStageReport{Objects: uint32(2*n + 1), retired: ma55Retired(n)}
	mustOKTB(t, writeAuthSimilarityTombstones(dir, &r))
	r.retired = nil
	return dir, r
}
func TestMA55Tombs(t *testing.T) {
	for _, n := range []int{0, 1, 4095, 4096, 4097, 131072, 1 << 20} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			dir, r := ma55Tomb(t, n)
			mustOK(t, readAuthSimilarityTombstones(dir, &r))
			if !slices.Equal(r.retired, ma55Retired(n)) {
				t.Fatalf("typed tombs mismatch, len=%d", len(r.retired))
			}
			t.Logf("MA55TOMB n=%d live=%d digest=%s", n, r.LiveObjects, r.TombstonesSHA)
		})
	}
}
func TestMA55TombRefusal(t *testing.T) {
	for _, kind := range []string{"short", "suffix", "digest", "order"} {
		t.Run(kind, func(t *testing.T) {
			dir, r := ma55Tomb(t, 10001)
			p := filepath.Join(dir, "tombstones.bin")
			data, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			want := "similarity tombstone digest or length mismatch"
			switch kind {
			case "short":
				data = data[:len(data)-1]
			case "suffix":
				data = append(data, 0)
			case "digest":
				r.TombstonesSHA = "wrong expected sha"
			case "order":
				binary.LittleEndian.PutUint32(data[3000*4:], 1)
				r.TombstonesSHA = fmt.Sprintf("%x", sha256.Sum256(data))
				want = "invalid or unordered similarity tombstone ID"
			}
			mustOK(t, os.WriteFile(p, data, 0o600))
			e = readAuthSimilarityTombstones(dir, &r)
			if e == nil || e.Error() != want {
				t.Fatalf("got %v, want %s", e, want)
			}
			t.Logf("MA55REFUSE case=%s error=%s", kind, e)
		})
	}
}

func ma55Digest(id uint32) [32]byte {
	var a [4]byte
	binary.LittleEndian.PutUint32(a[:], id)
	return sha256.Sum256(a[:])
}
func ma55Catalog(t testing.TB, rows int, retire bool) (authSimilarityStageReport, []byte) {
	t.Helper()
	dir := t.TempDir()
	r := authSimilarityStageReport{Directory: dir, Generation: 55, Objects: uint32(rows)}
	data := make([]byte, 12+44*rows)
	copy(data, "ZSC1")
	binary.LittleEndian.PutUint64(data[4:], r.Generation)
	for i := range rows {
		id := uint32(i + 1)
		sum := ma55Digest(id)
		row := data[12+44*i : 12+44*(i+1)]
		binary.LittleEndian.PutUint32(row, id)
		copy(row[4:36], sum[:])
		binary.LittleEndian.PutUint64(row[36:], uint64(id)*41+19)
		if retire && id%3 == 0 {
			r.retired = append(r.retired, id)
		}
	}
	r.CatalogSHA = fmt.Sprintf("%x", sha256.Sum256(data))
	mustOKTB(t, os.WriteFile(filepath.Join(dir, "catalog.zsc"), data, 0o600))
	mustOKTB(t, writeAuthSimilarityTombstones(dir, &r))
	return r, data
}
func ma55Verified(t testing.TB, r authSimilarityStageReport) {
	t.Helper()
	f, e := os.Open(filepath.Join(r.Directory, "catalog.zsc"))
	if e != nil {
		t.Fatal(e)
	}
	mustOKTB(t, verifyAuthSimilarityCatalog(f, r))
	mustOKTB(t, f.Close())
}

func TestMA55Catalog(t *testing.T) {
	for _, n := range []int{0, 12, 745, 8193, 65539} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			r, raw := ma55Catalog(t, n, true)
			ma55Verified(t, r)
			if n > 0 {
				d, e := writeAuthSimilarityStageRun(r.Directory, r.Generation, []authSimilarityEntry{{feature: 18731, id: 1}})
				if e != nil {
					t.Fatal(e)
				}
				r.Runs = append(r.Runs, d)
			}
			for _, mode := range []string{"unfiltered", "cached", "reconcile"} {
				var l *authDigestTable
				if mode != "unfiltered" {
					l = newAuthDigestTable(n)
					for i := 1; i <= n; i++ {
						if i%4 == 1 {
							l.put(ma55Digest(uint32(i)), 0)
						}
					}
				}
				dst := t.TempDir()
				var g bytes.Buffer
				dest := newAuthDigestTable(n)
				var retired, want []uint32
				e := reuseAuthSimilarityCatalog(r, dst, &g, dest, l, mode == "reconcile", &retired)
				if e != nil || !bytes.Equal(g.Bytes(), raw[12:]) {
					t.Fatalf("%d/%s catalog bytes diverged %v", n, mode, e)
				}
				for i := 1; i <= n; i++ {
					id := uint32(i)
					live := l != nil && i%4 == 1
					keep := false
					if (i%3 == 0 || mode == "reconcile") && !live {
						want = append(want, id)
					} else {
						keep = l == nil || live
					}
					sz, ok := dest.get(ma55Digest(id))
					if ok != keep || keep && sz != int64(id)*41+19 {
						t.Fatalf("%d/%s wrong catalog influence id=%d size=%d ok=%t", n, mode, id, sz, ok)
					}
				}
				if !slices.Equal(retired, want) {
					t.Fatal("retired exact order changed")
				}
				for _, d := range r.Runs {
					x, e := os.Stat(filepath.Join(r.Directory, d.Name))
					mustOK(t, e)
					y, e := os.Stat(filepath.Join(dst, d.Name))
					mustOK(t, e)
					if !os.SameFile(x, y) {
						t.Fatal("run no longer hardlinked")
					}
				}
				t.Logf("MA55CAT rows=%d mode=%s retired=%d catalog=%x", n, mode, len(retired), sha256.Sum256(g.Bytes()))
			}
		})
	}
}

const ma55Hot = 0xf10c12314781abe2

type ma55QData struct {
	q      *authSimilarityQuery
	counts map[uint64]map[uint32]bool
}

func ma55Query(t testing.TB, runs int, shape string) ma55QData {
	t.Helper()
	const objs = 17477
	r, _ := ma55Catalog(t, objs, false)
	if shape == "retired" {
		for i := 1; i <= objs; i++ {
			if i%4 != 0 {
				r.retired = append(r.retired, uint32(i))
			}
		}
		mustOKTB(t, writeAuthSimilarityTombstones(r.Directory, &r))
	}
	out := ma55QData{counts: map[uint64]map[uint32]bool{}}
	for k := 0; k < runs; k++ {
		rows := 96
		if k == runs-1 {
			rows = 384
		} // crosses the per-run bound/search path
		ent := make([]authSimilarityEntry, rows)
		for j := range ent {
			id := 1 + k*112 + j
			if shape != "disjoint" {
				id = 1 + (j*47+k*391)%objs
			}
			f := uint64(ma55Hot)
			if j%7 == 0 {
				f = uint64(k*131 + j + 9)
			}
			ent[j] = authSimilarityEntry{feature: f, id: uint32(id)}
			if out.counts[f] == nil {
				out.counts[f] = map[uint32]bool{}
			}
			out.counts[f][uint32(id)] = true
		}
		d, e := writeAuthSimilarityStageRun(r.Directory, r.Generation, ent)
		if e != nil {
			t.Fatal(e)
		}
		r.Runs = append(r.Runs, d)
	}
	q, e := openAuthSimilarityQuery(r)
	if e != nil {
		t.Fatal(e)
	}
	out.q = q
	t.Cleanup(q.close)
	return out
}

func ma55Newest(q ma55QData, feature uint64, limit int) []uint32 {
	var best []uint32
	for k := range q.counts[feature] {
		best = append(best, k)
	}
	slices.Sort(best)
	scan := min(limit+len(q.q.report.retired), authSimilarityRunScanLimit)
	best = best[max(0, len(best)-scan):]
	best = slices.DeleteFunc(best, func(x uint32) bool { _, yes := slices.BinarySearch(q.q.report.retired, x); return yes })
	return best[max(0, len(best)-limit):]
}
func TestMA55Query(t *testing.T) {
	for _, shape := range []string{"disjoint", "overlap", "retired"} {
		q := ma55Query(t, 96, shape)
		h := sha256.New()
		cases := 0
		for _, f := range []uint64{ma55Hot, 9, 7, 31, 1609, 1597, 17412, 0, 0xfa04f8} {
			for _, limit := range []int{1, 2, 4, 37, 63, 64, 127, 128, 136} {
				want := ma55Newest(q, f, limit)
				got, e := q.q.postingWindow(f, limit)
				if e != nil || !reflect.DeepEqual(want, got) {
					t.Fatalf("%s feature=%x limit=%d got nil=%t %v want nil=%t %v err=%v", shape, f, limit, got == nil, got, want == nil, want, e)
				}
				fmt.Fprintf(h, "%d %d %#v\n", f, limit, got)
				cases++
			}
		}
		t.Logf("MA55QUERY shape=%s runs=96 cases=%d receipt=%x", shape, cases, h.Sum(nil))
	}
}
func BenchmarkMA55Tombs(b *testing.B) {
	for _, n := range []int{16, 8192, 131072, 1 << 20} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			dir, r := ma55Tomb(b, n)
			b.ReportAllocs()
			for b.Loop() {
				v := r
				mustOKTB(b, readAuthSimilarityTombstones(dir, &v))
			}
		})
	}
}
func BenchmarkMA55Verify(b *testing.B) {
	for _, n := range []int{512, 16384, 131072} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r, _ := ma55Catalog(b, n, false)
			f, e := os.Open(filepath.Join(r.Directory, "catalog.zsc"))
			if e != nil {
				b.Fatal(e)
			}
			defer f.Close()
			b.ReportAllocs()
			for b.Loop() {
				if _, e = f.Seek(0, io.SeekStart); e != nil {
					b.Fatal(e)
				}
				mustOKTB(b, verifyAuthSimilarityCatalog(f, r))
			}
		})
	}
}
func BenchmarkMA55Reuse(b *testing.B) {
	for _, n := range []int{4096, 131072} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			r, raw := ma55Catalog(b, n, true)
			destDir := b.TempDir()
			var out bytes.Buffer
			out.Grow(len(raw))
			b.ReportAllocs()
			for b.Loop() {
				out.Reset()
				dest := newAuthDigestTable(n)
				var retired []uint32
				mustOKTB(b, reuseAuthSimilarityCatalog(r, destDir, &out, dest, nil, false, &retired))
			}
		})
	}
}
func BenchmarkMA55Query(b *testing.B) {
	for _, c := range []struct {
		shape string
		runs  int
		f     uint64
	}{
		{"disjoint", 32, ma55Hot}, {"overlap", 128, ma55Hot}, {"retired", 128, ma55Hot}, {"overlap", 128, 0xfa04f8},
	} {
		b.Run(fmt.Sprintf("%s/R%d/%x", c.shape, c.runs, c.f), func(b *testing.B) {
			q := ma55Query(b, c.runs, c.shape)
			b.ReportAllocs()
			for b.Loop() {
				if _, e := q.q.postingWindow(c.f, 64); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
