package main

import (
	"context"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestDF38MetadataScale (E5, opt-in: ZEROS3_DF38_SCALE=1): root manifests of 10^4 to
// 10^6 protected identifiers: manifest bytes, encode/decode time, the merge of
// three 50%-overlapping roots into the collector's protected set, lookup cost,
// and the heap the merge holds.
func TestDF38MetadataScale(t *testing.T) {
	if os.Getenv("ZEROS3_DF38_SCALE") == "" {
		t.Skip("set ZEROS3_DF38_SCALE=1 (DF38 metadata scale lane)")
	}
	sizes := []int{10_000, 100_000, 1_000_000}
	if v := os.Getenv("ZEROS3_DF38_SCALE_MAX"); v != "" {
		var max int
		fmt.Sscan(v, &max)
		sizes = slicesFilter(sizes, func(n int) bool { return n <= max })
	}
	fmt.Printf("ids\tmanifest_bytes\tencode_ms\tdecode_ms\tmerge3_ms\tunion\tlookup_ns\theap_mib\n")
	for _, n := range sizes {
		entry := func(i int) remoteRootEntry {
			var e remoteRootEntry
			e.Kind, e.Size = 1, int64(4<<20+i)
			// sorted, distinct ids: the index in the leading bytes
			e.ID[0], e.ID[1], e.ID[2], e.ID[3] = byte(i>>24), byte(i>>16), byte(i>>8), byte(i)
			e.SHA256 = e.ID
			e.SHA256[31] = 1
			return e
		}
		roots := make([][]byte, 3)
		var enc, dec time.Duration
		for r := range roots {
			m := remoteRootManifest{Repository: strings.Repeat("a", 32), Backup: fmt.Sprintf("20261204-12000%d-0123456789abcdef", r), StoreID: "s", Created: time.Now(), InventoryBytes: 1}
			m.Entries = make([]remoteRootEntry, n)
			for i := range n {
				m.Entries[i] = entry(r*n/2 + i) // root r overlaps root r-1 by half
			}
			t0 := time.Now()
			b, err := m.encode()
			enc += time.Since(t0)
			if err != nil {
				t.Fatal(err)
			}
			roots[r] = b
		}
		runtime.GC()
		var ms0, ms1 runtime.MemStats
		runtime.ReadMemStats(&ms0)
		t0 := time.Now()
		p := &remoteProtectedSet{roots: 3}
		for _, b := range roots {
			t1 := time.Now()
			m, err := decodeRemoteRootManifest(b)
			dec += time.Since(t1)
			if err != nil {
				t.Fatal(err)
			}
			p.entries = append(p.entries, m.Entries...)
		}
		p.merge()
		merge := time.Since(t0)
		runtime.ReadMemStats(&ms1)
		if want := n * 2; len(p.entries) != want {
			t.Fatalf("union %d, want %d", len(p.entries), want)
		}
		const probes = 200_000
		t2 := time.Now()
		hits := 0
		for i := range probes {
			e := entry(i * 7 % (3 * n))
			key := "packs/" + fmt.Sprintf("%x", e.ID) + packFileSuffix
			if p.has(key) {
				hits++
			}
		}
		lookup := time.Since(t2) / probes
		if hits == 0 {
			t.Fatal("no lookups hit")
		}
		fmt.Printf("%d\t%d\t%.1f\t%.1f\t%.1f\t%d\t%d\t%.1f\n", n, len(roots[0]), float64(enc.Microseconds())/3000, float64(dec.Microseconds())/3000,
			float64(merge.Microseconds())/1000, len(p.entries), lookup.Nanoseconds(), float64(ms1.TotalAlloc-ms0.TotalAlloc)/(1<<20))
		runtime.KeepAlive(p)
	}
}

func slicesFilter(in []int, keep func(int) bool) []int {
	var out []int
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// TestDF38Economics (E1-E4, opt-in: ZEROS3_DF38_ECON=1): three overlapping roots
// over mixed churn (each round deletes two keys and adds two offloaded ones),
// then release one by one. Prints, per step: remote requests/bytes, payload
// objects/bytes in the bucket against what the live stubs need (DF37 and
// grace-only retention keep only that after the grace period), and the
// artifact's apparent versus allocated size.
func TestDF38Economics(t *testing.T) {
	if os.Getenv("ZEROS3_DF38_ECON") == "" {
		t.Skip("set ZEROS3_DF38_ECON=1 (DF38 economics lane)")
	}
	r := newDF22Remote(t)
	dir, bodies := df38Setup(t, r, "econ", 12, 0)
	// Requests and bytes are counted at the wire by a proxy in front of the
	// remote, independent of the engine's own counters.
	var mu sync.Mutex
	count := map[string]int64{}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		op := q.Method
		if op == http.MethodGet && q.URL.Query().Has("list-type") {
			op = "LIST"
		}
		cw := &df38CountWriter{ResponseWriter: w}
		df38Forward(cw, q, r.url)
		mu.Lock()
		count[op]++
		count[op+"_B"] += cw.n + max(q.ContentLength, 0)
		mu.Unlock()
	}))
	t.Cleanup(proxy.Close)
	df38Repoint(t, dir, proxy.URL)
	snap := func() map[string]int64 {
		mu.Lock()
		defer mu.Unlock()
		out := map[string]int64{}
		for k, v := range count {
			out[k] = v
		}
		clear(count)
		return out
	}
	rng := rand.New(rand.NewPCG(38, 4))
	payload := func() (n int, b int64) {
		rs := mustRS(t, dir)
		objs, err := rs.list(context.Background(), "")
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range objs {
			if remoteObjectKeyOK(o.Key) {
				n, b = n+1, b+o.Size
			}
		}
		return
	}
	live := func() (int, int64) {
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		st := s.remoteStatus()
		return st.RemoteObjects, st.RemoteBytes
	}
	collect := func(label string) {
		snap()
		c, err := df38Collect(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		d := snap()
		pn, pb := payload()
		ln, lb := live()
		snap()
		fmt.Printf("collect\t%s\troots=%d\tGET=%d\tGET_B=%d\tLIST=%d\tDELETE=%d\tdeleted=%d\tkept_protected=%d\tbucket=%d/%d\tlive=%d/%d\tretained_x=%.2f\n",
			label, c.ProtectedRoots, d["GET"], d["GET_B"], d["LIST"], d["DELETE"], len(c.Deleted), c.KeptProtected, pn, pb, ln, lb, float64(pb)/float64(max(lb, 1)))
	}
	add := func(round int) {
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 2 {
			key := fmt.Sprintf("n%d-%d", round, i)
			body := make([]byte, 1_100_000)
			for k := range body {
				body[k] = byte(rng.IntN(256))
			}
			if _, err := s.PutObject("b", key, body, "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			bodies[key] = body
		}
		s.Close()
		if _, err := tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); err != nil {
			t.Fatal(err)
		}
		s, err = OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		opt := DefaultRemoteOffloadOptions()
		opt.Apply = true
		if _, err := s.remoteOffload(opt); err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
	collect("no-roots")
	var ids []string
	for round := 1; round <= 3; round++ {
		art := filepath.Join(t.TempDir(), "b")
		snap()
		b := df38Backup(t, dir, art)
		d := snap()
		ids = append(ids, b.Backup)
		cache := df38DirBytes(t, filepath.Join(dir, "remote-cache"))
		fmt.Printf("create\tround=%d\tobjects=%d\tobject_B=%d\tGET=%d\tGET_B=%d\tPUT=%d\tPUT_B=%d\tHEAD=%d\tLIST=%d\tmanifest_B=%d\tinventory_B=%d\tartifact_B=%d\tallocated_B=%d\tsource_remote_cache_B=%d\n",
			round, b.Objects, b.ObjectBytes, d["GET"], d["GET_B"], d["PUT"], d["PUT_B"], d["HEAD"], d["LIST"], b.ManifestBytes, b.InventoryBytes, b.Bytes, b.Allocated, cache)
		df38Churn(t, dir, bodies, 2)
		add(round)
		collect(fmt.Sprintf("after-round-%d", round))
	}
	for i, id := range ids {
		if _, err := RemoteBackupRelease(dir, id, true); err != nil {
			t.Fatal(err)
		}
		collect(fmt.Sprintf("released-%d", i+1))
	}
	df38Read(t, dir, bodies)
}

type df38CountWriter struct {
	http.ResponseWriter
	n int64
}

func (w *df38CountWriter) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.n += int64(n)
	return n, err
}

func df38DirBytes(t *testing.T, dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}
