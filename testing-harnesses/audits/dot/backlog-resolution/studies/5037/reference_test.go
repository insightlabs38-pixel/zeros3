package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestNativeLender5037(t *testing.T) {
	if runtime.GOMAXPROCS(0) < 2 {
		t.Fatal("at least two processors required")
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root := os.Getenv("ZS_GO_ROOT")
	var source []byte
	var files int
	e = filepath.WalkDir(filepath.Join(root, "src"), func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(source) >= 24<<20 {
			return fs.SkipAll
		}
		if d.IsDir() || filepath.Ext(p) != ".go" {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(b) == 0 {
			return nil
		}
		source = append(source, b...)
		files++
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(source) < 20<<20 {
		t.Fatal(len(source))
	}
	vol, e := s.VolumeCreate(int64(len(source))+4096, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(vol.Volume, vol.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt(source, 0); e != nil {
		t.Fatal(e)
	}
	vol, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	creds := Credentials{AccessKeyID: "local-reference", SecretAccessKey: "local-reference-key"}
	srv := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: creds, Region: "us-east-1", HTTPClient: srv.Client()}
	read := func(off int64, n int64) error {
		q := volValues("volume", vol.Volume, "generation", vol.Gen, "offset", off, "length", n)
		r, b, e := cfg.signAndDo(ctx, http.MethodGet, zeros3VolumePrefix+"read?"+q.Encode(), nil, nil)
		if e != nil {
			return e
		}
		if r.StatusCode != 200 || !bytes.Equal(b, source[off:off+n]) {
			return fmt.Errorf("native read %d bytes status %d", len(b), r.StatusCode)
		}
		return nil
	}
	// Admission checks over actual local read; long feed and archive paths are excluded from the signal.
	lendNativeProbe5037 = true
	defer func() { lendNativeProbe5037 = false }()
	if lendNativeForeground5037(http.MethodGet, zeros3ChangesPath) || lendNativeForeground5037(http.MethodGet, zeros3ExportPath) || !lendNativeForeground5037(http.MethodPost, zeros3TreePrefix+"apply") {
		t.Fatal("classification")
	}
	at := s.lender.nativeLast5037.Load()
	if e = read(0, 4096); e != nil {
		t.Fatal(e)
	}
	if s.lender.nativeLast5037.Load() <= at || s.lender.nativeInflight5037.Load() != 0 {
		t.Fatal("native request not tracked")
	}
	at = s.lender.nativeLast5037.Load()
	d, e := (nbdStore{s: s}).open(vol.Volume, vol.Gen, false)
	if e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 4096)
	if _, e = d.ReadAt(b, 0); e != nil || !bytes.Equal(b, source[:4096]) {
		t.Fatal(e)
	}
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	if s.lender.nativeLast5037.Load() <= at || s.lender.nativeInflight5037.Load() != 0 {
		t.Fatal("NBD request not tracked")
	}
	export := func(workers string) ([32]byte, error) {
		q := url.Values{"format": {"archive"}, "volume": {fmt.Sprintf("%s@%d", vol.Volume, vol.Gen)}, "compression": {"lzma"}}
		if workers != "" {
			q.Set("workers", workers)
		}
		body, e := openExport(cfg, q)
		if e != nil {
			return [32]byte{}, e
		}
		defer body.Close()
		h := sha256.New()
		_, e = io.Copy(h, body)
		var sum [32]byte
		h.Sum(sum[:0])
		return sum, e
	}
	stockSHA, e := export("1")
	if e != nil {
		t.Fatal(e)
	}
	for rep := 0; rep < 4; rep++ {
		candidate := rep%2 == 1
		lendNativeProbe5037 = candidate
		s.lender.nativeLast5037.Store(0)
		s.lender.last.Store(0)
		before := s.lender.budget()
		s.lender.mu.Lock()
		nativeBefore := s.lender.nativeBusy5037
		s.lender.mu.Unlock()
		var mu sync.Mutex
		var durations []int64
		var errs []error
		stop := make(chan struct{})
		ready := make(chan struct{}, 2)
		var wg sync.WaitGroup
		for worker := range 2 {
			wg.Go(func() {
				for i := 0; ; i++ {
					select {
					case <-stop:
						return
					default:
					}
					off := int64((worker*17+i*19)%(len(source)/(64<<10))) * (64 << 10)
					start := time.Now()
					e := read(off, 64<<10)
					lat := time.Since(start).Microseconds()
					mu.Lock()
					durations = append(durations, lat)
					if e != nil {
						errs = append(errs, e)
					}
					mu.Unlock()
					if i == 0 {
						ready <- struct{}{}
					}
					if e != nil {
						return
					}
					time.Sleep(5 * time.Millisecond)
				}
			})
		}
		<-ready
		<-ready
		start := time.Now()
		sha, e := export("")
		elapsed := time.Since(start)
		close(stop)
		wg.Wait()
		if e != nil || len(errs) != 0 || sha != stockSHA {
			t.Fatal(e, errs, sha, stockSHA)
		}
		if len(durations) < 2 {
			t.Fatal("missing foreground samples")
		}
		slices.Sort(durations)
		after := s.lender.budget()
		s.lender.mu.Lock()
		nativeAfter := s.lender.nativeBusy5037
		s.lender.mu.Unlock()
		t.Logf("source_files=%d source_bytes=%d source_sha=%x rep=%d candidate=%v archive_sha=%x archive_ms=%d reads=%d p50_us=%d p99_us=%d granted=%d denied_native=%d denied_sched=%d exact=true", files, len(source), sha256.Sum256(source), rep, candidate, sha, elapsed.Milliseconds(), len(durations), durations[len(durations)/2], durations[min(len(durations)-1, len(durations)*99/100)], after.Granted-before.Granted, nativeAfter-nativeBefore, after.Declined-before.Declined)
	}
}
