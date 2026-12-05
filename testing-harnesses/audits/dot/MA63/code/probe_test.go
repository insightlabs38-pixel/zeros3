package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func ma63Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func ma63Write(t testing.TB, path string, b []byte) {
	t.Helper()
	ma63Must(t, os.MkdirAll(filepath.Dir(path), 0700))
	ma63Must(t, os.WriteFile(path, b, 0600))
}
func ma63Cache(t testing.TB, budget int64) *rgPlanCache {
	return &rgPlanCache{dir: filepath.Join(t.TempDir(), rgPlanCacheDir), budget: budget, start: time.Now(), used: map[string]bool{}}
}
func TestMA63ExactCacheBytes(t *testing.T) {
	c := ma63Cache(t, 64<<20)
	r := rand.New(rand.NewSource(20261205))
	for i, n := range []int{0, 1, 67, 1024, 32 << 10, 64 << 10, 1 << 20, 257, 97, 4096} {
		key := sha256.Sum256([]byte(fmt.Sprint("fixture", i)))
		b := make([]byte, n)
		if i%2 == 0 {
			r.Read(b)
		} else {
			for j := range b {
				b[j] = byte(31 + j%13)
			}
		}
		c.put('D', key, b)
		f, err := os.ReadFile(c.path(key))
		ma63Must(t, err)
		got := c.get('D', key)
		if got == nil || !bytes.Equal(got, b) {
			t.Fatal("planner cache roundtrip", i, n, len(got))
		}
		t.Logf("MA63CACHE exact=%x raw=%d file=%d", sha256.Sum256(f), n, len(f))
	}
}
func TestMA63Reservation(t *testing.T) {
	c := ma63Cache(t, 2*4096)
	a, b := sha256.Sum256([]byte("a")), sha256.Sum256([]byte("b"))
	c.put('E', a, []byte("initial estimate"))
	c.put('E', a, []byte("replacement estimate"))
	c.put('E', b, []byte("new estimate"))
	got, ok := c.get('E', b), bytes.Equal(c.get('E', a), []byte("replacement estimate"))
	t.Logf("MA63RESERVE observed=%d skipped=%d allocated_estimate=%d replacement=%t new=%t", c.st.Written, c.st.Skipped, c.total, ok, got != nil)
	if os.Getenv("MA63_EXPECT_RESERVE_FIX") == "1" && (got == nil || !ok || c.total != 8192) {
		t.Fatal("replacement double-charged available cache space")
	}
}
func TestMA63FailedWrite(t *testing.T) {
	c := ma63Cache(t, 2*4096)
	ma63Write(t, c.dir, []byte("ordinary file instead of cache dir"))
	c.put('E', sha256.Sum256([]byte("pending entry")), []byte("scratch"))
	t.Logf("MA63FAILEDWRITE written=%d phantom=%d", c.st.Written, c.total)
	if c.st.Written != 0 {
		t.Fatal("impossible cache directory wrote")
	}
	if os.Getenv("MA63_EXPECT_RESERVE_FIX") == "1" && c.total != 0 {
		t.Fatal("unsuccessful write consumed a cache reservation")
	}
}
func TestMA63Scan(t *testing.T) {
	c := ma63Cache(t, 1<<25)
	base := time.Now().Add(-3 * time.Hour).Truncate(time.Second)
	var want []rgPlanEnt
	for i := 257; i >= 0; i-- {
		name := fmt.Sprintf("file-%04d", i)
		p := filepath.Join(c.dir, name)
		stamp := base.Add(time.Duration(i%13) * time.Second)
		ma63Write(t, p, make([]byte, 40+i%697))
		ma63Must(t, os.Chtimes(p, stamp, stamp))
		fi, err := os.Stat(p)
		ma63Must(t, err)
		want = append(want, rgPlanEnt{name, max(fi.Size(), fi.Sys().(*syscall.Stat_t).Blocks*512), fi.ModTime()})
	}
	old, newer := filepath.Join(c.dir, "tmp-old"), filepath.Join(c.dir, "tmp-new")
	ma63Write(t, old, []byte("staging"))
	ma63Write(t, newer, []byte("staging"))
	ma63Must(t, os.Chtimes(old, base, base))
	ma63Must(t, os.Mkdir(filepath.Join(c.dir, "not-a-file"), 0700))
	ma63Must(t, os.Symlink("not-a-file", filepath.Join(c.dir, "not-regular")))
	slices.SortFunc(want, func(a, b rgPlanEnt) int {
		if x := a.t.Compare(b.t); x != 0 {
			return x
		}
		if a.name < b.name {
			return -1
		}
		if a.name > b.name {
			return 1
		}
		return 0
	})
	c.scan()
	var total int64
	for _, x := range want {
		total += x.size
	}
	if !slices.Equal(want, c.old) || total != c.total {
		t.Fatal("LRU inventory mismatch", c.total, total, len(c.old))
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("old staging not cleared", err)
	}
	if _, err := os.Stat(newer); err != nil {
		t.Fatal("fresh staging removed", err)
	}
	h := sha256.New()
	for _, x := range c.old {
		fmt.Fprintf(h, "%s\x00%d\n", x.name, x.size)
	}
	t.Logf("MA63SCAN files=%d bytes=%d order=%x", len(c.old), total, h.Sum(nil))
	for _, x := range c.old {
		if x.name == "file-0003" || x.name == "file-0143" {
			c.use(filepath.Join(c.dir, x.name))
		}
	}
	c.finish(true)
	if c.st.Files != 2 || c.st.Evicted != len(want)-2 {
		t.Fatal("LRU used entries lost or other entries retained", c.st)
	}
}
func TestMA63MemoScope(t *testing.T) {
	root := t.TempDir()
	s := &Store{root: root}
	p := OptimizePolicy{}
	ask := func() [32]byte { r, err := s.authorityMemoKey(context.Background(), p); ma63Must(t, err); return r }
	journal := filepath.Join(root, "journal", "visibility.log")
	ma63Write(t, journal, []byte("simulated journal byte string"))
	data := filepath.Join(root, "metadata", "inventory")
	ma63Write(t, data, []byte("fixture object metadata"))
	h := ask()
	ma63Write(t, filepath.Join(root, "tmp", "working"), []byte("staging"))
	ma63Write(t, filepath.Join(root, rgPlanCacheDir, "fixture"), []byte("disposable cache"))
	ma63Write(t, filepath.Join(root, remoteDiskCacheDir, "fixture"), []byte("disposable cache"))
	if got := ask(); got != h {
		t.Fatal("excluded derived state affected key")
	}
	now := time.Now().Add(-time.Hour)
	ma63Must(t, os.Chtimes(journal, now, now))
	if got := ask(); got != h {
		t.Fatal("clean journal timestamp affected key")
	}
	ma63Write(t, journal, []byte("Simulated journal byte string"))
	j := ask()
	if j == h {
		t.Fatal("same-size journal content change didn't affect key")
	}
	p.MaxTargets = 12
	k := ask()
	if k == j {
		t.Fatal("optimizer policy omitted from memo")
	}
	ma63Write(t, data, []byte("changed metadata bytes"))
	if z := ask(); z == k {
		t.Fatal("metadata inventory change didn't affect key")
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, err := s.authorityMemoKey(ctx, p); !errors.Is(err, context.Canceled) {
		t.Fatal("memo did not propagate cancellation", err)
	}
}
func ma63Many(t testing.TB, root string, n int) {
	t.Helper()
	for i := range n {
		p := filepath.Join(root, fmt.Sprintf("%06d", i))
		ma63Write(t, p, []byte("a small reproducible cache metadata fixture"))
	}
}

var ma63Digest [32]byte
var ma63Total int64

func BenchmarkMA63Memo(b *testing.B) {
	for _, n := range []int{0, 128, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			root := b.TempDir()
			ma63Many(b, filepath.Join(root, "inventory"), n)
			s := &Store{root: root}
			ctx := context.Background()
			bin, err := os.Executable()
			ma63Must(b, err)
			fi, err := os.Stat(bin)
			ma63Must(b, err)
			_, err = s.authorityMemoKey(ctx, OptimizePolicy{})
			ma63Must(b, err)
			b.ReportAllocs()
			b.ReportMetric(float64(fi.Size()), "binary_B")
			for b.Loop() {
				ma63Digest, err = s.authorityMemoKey(ctx, OptimizePolicy{})
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkMA63CacheWrite(b *testing.B) {
	for _, n := range []int{64, 4096, 65536, 1048576} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := ma63Cache(b, 1<<60)
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(i % 137)
			}
			var ks [16][32]byte
			for i := range ks {
				ks[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
			}
			x := 0
			b.ReportAllocs()
			for b.Loop() {
				c.put('D', ks[x%len(ks)], data)
				x++
			}
			if c.st.Written != x {
				b.Fatal("timing cache unexpectedly skipped write", c.st.Written, x)
			}
		})
	}
}
func BenchmarkMA63Scan(b *testing.B) {
	for _, n := range []int{128, 1024, 8192} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			c := ma63Cache(b, 1<<60)
			ma63Many(b, c.dir, n)
			b.ReportAllocs()
			for b.Loop() {
				c.scanned = false
				c.scan()
				ma63Total = c.total
			}
			if len(c.old) != n {
				b.Fatal("scan failed", len(c.old), n)
			}
		})
	}
}

func TestMA63ExistingReservation(t *testing.T) {
	c := ma63Cache(t, 2*4096)
	a, b := sha256.Sum256([]byte("existing")), sha256.Sum256([]byte("other"))
	c.put('E', a, []byte("keeper"))
	p := &rgPlanCache{dir: c.dir, budget: c.budget, start: time.Now(), used: map[string]bool{}}
	p.put('E', a, []byte("replacement"))
	p.put('E', b, []byte("extra"))
	accepted := p.get('E', b) != nil
	if !bytes.Equal(p.get('E', a), []byte("replacement")) {
		t.Fatal("existing entry lost")
	}
	t.Logf("MA63EXISTING writes=%d skips=%d final_first_pass=%d new=%t", p.st.Written, p.st.Skipped, p.total, accepted)
	if os.Getenv("MA63_EXPECT_RESERVE_FIX") == "1" && (!accepted || p.total != 8192) {
		t.Fatal("existing file was charged twice")
	}
}
func TestMA63ShrinkReservation(t *testing.T) {
	c := ma63Cache(t, 3*4096)
	a, b := sha256.Sum256([]byte("large then small")), sha256.Sum256([]byte("intermediate"))
	payload := make([]byte, 2*4096+53)
	rand.New(rand.NewSource(7910)).Read(payload)
	c.put('E', a, payload)
	if !bytes.Equal(c.get('E', a), payload) {
		t.Fatal("precondition large writer wasn't stored")
	}
	c.put('E', a, []byte("small"))
	c.put('E', b, []byte("new"))
	fresh := c.get('E', b) != nil
	shrink := bytes.Equal(c.get('E', a), []byte("small"))
	t.Logf("MA63SHRINK writes=%d skips=%d allocation=%d shrunk=%t new=%t", c.st.Written, c.st.Skipped, c.total, shrink, fresh)
	if os.Getenv("MA63_EXPECT_RESERVE_FIX") == "1" && (!fresh || !shrink || c.total != 8192) {
		t.Fatal("shrinking replacement did not release its previous charge")
	}
}
func TestMA63IndependentCacheWriters(t *testing.T) {
	for i := range 4 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			c := ma63Cache(t, 32<<20)
			r := rand.New(rand.NewSource(int64(20261205 + i)))
			for k := range 8 {
				raw := make([]byte, (k+1)*1709)
				r.Read(raw)
				key := sha256.Sum256(raw)
				c.put('F', key, raw)
				if got := c.get('F', key); !bytes.Equal(got, raw) {
					t.Fatal("parallel cache writer mixed its output")
				}
			}
		})
	}
}
