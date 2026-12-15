package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type ma3748Entry struct {
	t *nsTable
	i int
}
type ma3748Rows struct {
	tally   [2]int
	bucket  map[string]int
	err     error
	scratch []byte
}

func ma3748Window(j ma3748Entry, b []byte, w *ma3748Rows, strs []string) {
	if w.err != nil {
		return
	}
	if len(b) < 12 || crc32.Checksum(b[:len(b)-4], castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
		w.err = errNSCorrupt
		return
	}
	var next []byte
	if j.i+1 < j.t.pages() {
		next = j.t.firstKey(j.i + 1)
	}
	if w.err = nsValidatePage(b, j.t.firstKey(j.i), next); w.err != nil {
		return
	}
	var n int
	n, w.err = nsCheckRows(b, j.t.hist, strs, &w.scratch, w.bucket)
	w.tally[btoi(j.t.hist)] += n
}
func ma3748Once(g *nsGen, size int64, workers int) error {
	h := sha256.New()
	body := size - sha256.Size
	obj, hist := g.tables()
	roster := make([]ma3748Entry, 0, obj.pages()+hist.pages())
	for _, t := range []*nsTable{obj, hist} {
		for i := range t.pages() {
			roster = append(roster, ma3748Entry{t, i})
		}
	}
	target := int64(1 << 20)
	if workers == 1 {
		target = 1
	}
	var at int64
	var buf []byte
	gaps := make([]byte, 64<<10)
	totals := make([]ma3748Rows, workers)
	for i := range totals {
		totals[i].bucket = map[string]int{}
	}
	for lo := 0; lo < len(roster); {
		j := roster[lo]
		start := int64(j.t.dir.Off[j.i])
		end := start + int64(j.t.dir.Len[j.i])
		if start < at || end > body {
			return errNSCorrupt
		}
		if start > at {
			if _, e := io.CopyBuffer(h, io.NewSectionReader(g.f, at, start-at), gaps); e != nil {
				return e
			}
		}
		hi := lo + 1
		for hi < len(roster) {
			k := roster[hi]
			p := int64(k.t.dir.Off[k.i])
			q := p + int64(k.t.dir.Len[k.i])
			if p < end || q > body {
				return errNSCorrupt
			}
			if q-start > target {
				break
			}
			end = q
			hi++
		}
		n := int(end - start)
		if cap(buf) < n {
			buf = make([]byte, n)
		}
		buf = buf[:n]
		if _, e := g.f.ReadAt(buf, start); e != nil {
			return e
		}
		h.Write(buf)
		var wg sync.WaitGroup
		do := func(w int) {
			for k := lo + w; k < hi; k += workers {
				j := roster[k]
				p := int64(j.t.dir.Off[j.i]) - start
				ma3748Window(j, buf[p:p+int64(j.t.dir.Len[j.i])], &totals[w], g.strs)
			}
		}
		if workers == 1 {
			do(0)
		} else {
			for w := 0; w < min(workers, hi-lo); w++ {
				w := w
				wg.Go(func() { do(w) })
			}
			wg.Wait()
		}
		lo, at = hi, end
	}
	if at < body {
		if _, e := io.CopyBuffer(h, io.NewSectionReader(g.f, at, body-at), gaps); e != nil {
			return e
		}
	}
	var want [sha256.Size]byte
	if _, e := g.f.ReadAt(want[:], body); e != nil || !bytes.Equal(want[:], h.Sum(nil)) {
		return errors.New("namespace generation: checksum mismatch")
	}
	var total [2]int
	buckets := map[string]int{}
	for _, w := range totals {
		if w.err != nil {
			return w.err
		}
		for i := range total {
			total[i] += w.tally[i]
		}
		for b, n := range w.bucket {
			buckets[b] += n
		}
	}
	if total[0] != obj.dir.Rows || total[1] != hist.dir.Rows {
		return errors.New("namespace generation: row counts disagree with the pages")
	}
	for _, b := range g.meta.Buckets {
		if buckets[b.Name] != b.Count {
			return fmt.Errorf("namespace generation: bucket %q has %d rows, the trailer says %d", b.Name, buckets[b.Name], b.Count)
		}
		delete(buckets, b.Name)
	}
	if len(buckets) != 0 {
		return errors.New("namespace generation: rows for an unknown bucket")
	}
	return nil
}

func ma3748Counter(t *testing.T) int64 {
	b, e := os.ReadFile("/proc/self/io")
	mustOK(t, e)
	for _, l := range strings.Split(string(b), "\n") {
		if x, ok := strings.CutPrefix(l, "rchar:"); ok {
			v, e := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
			mustOK(t, e)
			return v
		}
	}
	t.Fatal("rchar unavailable")
	return -1
}
func TestMA3748Once(t *testing.T) {
	root := os.Getenv("MA3748_ROOT")
	label, rounds := "large", 5
	if os.Getenv("MA3748_RACE") == "1" {
		label, rounds = "small", 1
	}
	var fixture string
	for _, k := range []string{"ma3716", "ma3688"} {
		f := filepath.Join(root, k, "tmp", "seed-"+label, "archive", "journal", "namespace-v4.zck")
		if _, e := os.Stat(f); e == nil {
			fixture = f
			break
		}
	}
	if fixture == "" {
		useProductionLayout(t)
		d := t.TempDir()
		s, e := OpenStore(d)
		mustOK(t, e)
		defer s.Close()
		mustOK(t, s.CreateBucket("b"))
		keys, versions := 128, 16
		if label == "large" {
			keys, versions = 384, 64
		}
		for i := 0; i < keys; i++ {
			for j := 0; j < versions; j++ {
				_, e := s.PutObject("b", fmt.Sprintf("archive/%04d", i), []byte(fmt.Sprintf("test:%d:%d", i, j)), "text/plain", nil)
				mustOK(t, e)
			}
		}
		s.ns.wg.Wait()
		mustOK(t, s.nsPublishNow(1))
		s.ns.wg.Wait()
		fixture = filepath.Join(d, "journal", "namespace-v4.zck")
	}
	raw, e := os.ReadFile(fixture)
	mustOK(t, e)
	if len(raw) < 65536 {
		t.Fatal("insufficient real generation footprint")
	}
	t.Logf("MA3748 fixture bytes=%d hash=%x", len(raw), sha256.Sum256(raw))
	f, e := os.Open(fixture)
	mustOK(t, e)
	defer f.Close()
	g, verify, e := openNSGen(f, nil)
	mustOK(t, e)
	var pageBytes uint64
	for _, dir := range []nsDirectory{g.meta.Obj, g.meta.Hist} {
		for _, n := range dir.Len {
			pageBytes += uint64(n)
		}
	}
	t.Logf("MA3748 budget bodyAndDigest=%d duplicatedPageBytes=%d", len(raw), pageBytes)
	for r := 0; r < rounds; r++ {
		arms := []int{0, 1, 2, 3}
		if r%2 != 0 {
			arms = []int{3, 2, 1, 0}
		}
		for _, a := range arms {
			old := ma3748Counter(t)
			var x, y runtime.MemStats
			runtime.ReadMemStats(&x)
			start := time.Now()
			switch a {
			case 0, 3:
				mustOK(t, verify())
				mustOK(t, g.check())
			case 1:
				mustOK(t, ma3748Once(g, int64(len(raw)), 1))
			case 2:
				mustOK(t, ma3748Once(g, int64(len(raw)), 2))
			}
			ns := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&y)
			t.Logf("MA3748 price name=%s r=%d arm=%d ns=%d alloc=%d read=%d", label, r, a, ns, y.TotalAlloc-x.TotalAlloc, ma3748Counter(t)-old)
		}
	}
	t.Run("damaged-digest", func(t *testing.T) {
		bad := bytes.Clone(raw)
		bad[len(bad)-1] ^= 1 // leave all page bytes and metadata intact
		p := filepath.Join(t.TempDir(), "altered-digest.zck")
		mustOK(t, os.WriteFile(p, bad, 0600))
		f, e := os.Open(p)
		mustOK(t, e)
		defer f.Close()
		c, check, e := openNSGen(f, nil)
		mustOK(t, e)
		e = check()
		if e == nil {
			t.Fatal("stock accepted wrong file digest")
		}
		for _, workers := range []int{1, 2} {
			if p := ma3748Once(c, int64(len(bad)), workers); p == nil || p.Error() != e.Error() {
				t.Fatalf("full file digest handling changed: %v vs %v", p, e)
			}
		}
	})
	t.Log("MA3748 exact: native object/history pages, row counts, and full digest checked")
}
