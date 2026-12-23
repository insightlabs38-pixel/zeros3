package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func seg220Body(i, n int) []byte {
	b := make([]byte, n)
	r := rand.New(rand.NewSource(int64(i) + 4197))
	r.Read(b)
	return b
}
func seg220Check(t *testing.T, s *Store, n, size int) {
	t.Helper()
	for i := 0; i < n; i++ {
		k := fmt.Sprintf("k/%06d", i)
		_, m, e := s.headServed("b", k)
		if e != nil {
			t.Fatal(k, e)
		}
		want := seg220Body(i, size)
		got, e := s.readServedRange(m, 0, int64(size))
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal(k, e, sha256.Sum256(got))
		}
	}
	p, e := s.Verify(true)
	if e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
}
func seg220Put(s *Store, i, size int) error {
	_, e := seal199Put(s, "b", fmt.Sprintf("k/%06d", i), seg220Body(i, size), "application/octet-stream", nil)
	return e
}
func seg220Quantile(ds []time.Duration, q float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	slices.Sort(ds)
	return ds[int(q*float64(len(ds)-1))]
}
func seg220Empty(root string) (string, error) {
	es, e := os.ReadDir(filepath.Join(root, segDirName))
	if e != nil {
		return "", e
	}
	for _, f := range es {
		if _, _, ok := parseSegName(f.Name()); !ok {
			continue
		}
		fi, e := f.Info()
		if e != nil {
			continue
		}
		if fi.Size() == packHeaderSize {
			return filepath.Join(root, segDirName, f.Name()), nil
		}
	}
	return "", nil
}
func TestBacklogSeg220Roll(t *testing.T) {
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	const size = 48 << 10
	for _, cfg := range []struct {
		name, parent string
		target       int64
		n, rounds    int
	}{
		{"ext4", os.Getenv("ZEROS3_SEG220_EXT4"), 1 << 20, 160, 4},
		{"tmpfs", "", 32 << 20, 1450, 2},
	} {
		if cfg.name == "ext4" && cfg.parent == "" {
			continue
		}
		t.Run(cfg.name, func(t *testing.T) {
			segTargetBytes, segMinSealBytes = cfg.target, cfg.target/4
			for rep := 0; rep < cfg.rounds; rep++ {
				dir, e := os.MkdirTemp(cfg.parent, "seg220-")
				if e != nil {
					t.Fatal(e)
				}
				func() {
					defer os.RemoveAll(dir)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					var all, rolled, ordinary []time.Duration
					at := time.Now()
					for i := 0; i < cfg.n; i++ {
						raw := seg220Body(i, size)
						before := s.segs.nRolls.Load()
						start := time.Now()
						_, e = seal199Put(s, "b", fmt.Sprintf("k/%06d", i), raw, "application/octet-stream", nil)
						if e != nil {
							t.Fatal(e)
						}
						d := time.Since(start)
						all = append(all, d)
						if s.segs.nRolls.Load() > before {
							rolled = append(rolled, d)
						} else {
							ordinary = append(ordinary, d)
						}
					}
					elapsed := time.Since(at)
					if len(rolled) < 2 {
						t.Fatalf("need actual rolls, got %d", len(rolled))
					}
					t.Logf("family=%s rep=%d n=%d wall=%s rolls=%d roll_p50=%s roll_p95=%s normal_p50=%s normal_p95=%s all_p99=%s", cfg.name, rep, cfg.n, elapsed, len(rolled), seg220Quantile(rolled, .5), seg220Quantile(rolled, .95), seg220Quantile(ordinary, .5), seg220Quantile(ordinary, .95), seg220Quantile(all, .99))
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					seg220Check(t, s, cfg.n, size)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				}()
			}
		})
	}
}
func TestBacklogSeg220Concurrent(t *testing.T) {
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 1<<20, 1<<18
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 192
	const size = 48 << 10
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := w; i < n; i += 4 {
				if e := seg220Put(s, i, size); e != nil {
					t.Error(e)
					return
				}
			}
		}(w)
	}
	for i := 0; i < 3; i++ {
		time.Sleep(2 * time.Millisecond)
		s.sealSegments()
	}
	wg.Wait()
	s.sealSegments()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	seg220Check(t, s, n, size)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogSeg220Child(t *testing.T) {
	dir := os.Getenv("ZEROS3_SEG220_CHILD")
	if dir == "" {
		t.Skip("process-cut child only")
	}
	segTargetBytes, segMinSealBytes = 1<<20, 1<<18
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 13; i++ {
		if e = seg220Put(s, i, 48<<10); e != nil {
			t.Fatal(e)
		}
	}
	// In the stock lane simulate exactly the durable empty file that a
	// background preparation creates, never placing it in the locator.
	if os.Getenv("ZEROS3_SEG220_CANDIDATE") != "1" {
		if _, e = s.segs.newSegment(); e != nil {
			t.Fatal(e)
		}
	}
	until := time.Now().Add(time.Second)
	for {
		p, e := seg220Empty(dir)
		if e != nil {
			t.Fatal(e)
		}
		if p != "" {
			scan, e := scanSegmentFile(p)
			if e != nil || scan.badHdr || len(scan.entries) != 0 || scan.valid != packHeaderSize {
				t.Fatal(scan, e)
			}
			break
		}
		if time.Now().After(until) {
			t.Fatal("no prepared empty segment")
		}
		time.Sleep(time.Millisecond)
	}
	// Deliberate abrupt exit of an owned disposable test process, after all
	// operations acknowledged. No clean close, recovery must do its own work.
	os.Exit(0)
}
func TestBacklogSeg220Recovery(t *testing.T) {
	dir := t.TempDir()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run=^TestBacklogSeg220Child$", "-test.v")
	cmd.Env = append(os.Environ(), "ZEROS3_SEG220_CHILD="+dir)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	p, e := seg220Empty(dir)
	if e != nil || p == "" {
		t.Fatal("no abandoned header", p, e)
	}
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 1<<20, 1<<18
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unused header not retired", e)
	}
	seg220Check(t, s, 13, 48<<10)
	for i := 13; i < 32; i++ {
		if e = seg220Put(s, i, 48<<10); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	seg220Check(t, s, 32, 48<<10)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
