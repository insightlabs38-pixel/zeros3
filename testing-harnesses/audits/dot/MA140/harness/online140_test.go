package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMA140Online(t *testing.T) {
	assetPath := os.Getenv("ZS_MA140_ASSET")
	policy := os.Getenv("ZS_MA140_POLICY")
	load := os.Getenv("ZS_MA140_LOAD")
	if assetPath == "" || policy == "" || load == "" {
		t.Skip("MA140 seed/policy/load not set")
	}
	asset, err := os.ReadFile(assetPath)
	if err != nil || len(asset) < 2<<20 {
		t.Fatal("fixture asset", err, len(asset))
	}
	payload := func(id int) []byte {
		raw := make([]byte, 2<<20)
		for off := 0; off < len(raw); off += 32 << 10 {
			start := (id*71939 + off*743 + off*id*59) % (len(asset) - (32 << 10) + 1)
			copy(raw[off:off+(32<<10)], asset[start:])
			binary.LittleEndian.PutUint64(raw[off:], uint64(id)<<32|uint64(off))
		}
		return raw
	}
	root := t.TempDir()
	seed, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, seed.CreateBucket("online-test"))
	for i := range 12 {
		_, err = seed.PutObject("online-test", fmt.Sprintf("data-%03d", i), payload(i), "application/octet-stream", nil)
		mustOK(t, err)
	}
	fg := asset[:512<<10]
	_, err = seed.PutObject("online-test", "fg", fg, "application/octet-stream", nil)
	mustOK(t, err)
	mustOK(t, seed.Close())
	co := defaultCompactOptions()
	co.TargetBytes, co.MinBytes, co.Compress = 40<<20, 1, false
	summary, err := compactStore(root, co)
	mustOK(t, err)
	if summary.ChunksPacked < 128 {
		t.Fatalf("insufficient native parallel records: %d", summary.ChunksPacked)
	}
	store := b4OpenMaint(t, root)
	defer store.Close()
	if policy != "none" {
		store.backgroundYield = policy
	}
	srv, signer := newTestServerAndSignerFor(t, store)
	netSrv := httptest.NewServer(srv)
	defer netSrv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	type req struct {
		i    int
		when time.Time
	}
	type sample struct {
		req
		us  int64
		err error
	}
	do := func(x req) sample {
		method, path, want, wantCode := http.MethodGet, "/online-test/fg", fg[65536:69632], 206
		var body []byte
		rangeReq := true
		if load == "mixed" {
			switch {
			case x.i%19 == 3:
				method, path, want, wantCode, rangeReq = http.MethodPut, fmt.Sprintf("/online-test/write-%03d", x.i), nil, 200, false
				body = asset[(x.i*2719)%len(asset):]
				body = body[:min(len(body), 4096)]
			case x.i%5 == 2:
				method, want, wantCode, rangeReq = http.MethodHead, nil, 200, false
			}
		}
		r, err := http.NewRequestWithContext(ctx, method, netSrv.URL+path, bytes.NewReader(body))
		if err != nil {
			return sample{x, 0, err}
		}
		var opts *signOpts
		if rangeReq {
			r.Header.Set("Range", "bytes=65536-69631")
			opts = &signOpts{extraSignedHeaders: []string{"range"}}
		}
		signTestRequest(t, r, signer, path, "", body, time.Now(), opts)
		response, err := netSrv.Client().Do(r)
		if err != nil {
			return sample{x, 0, err}
		}
		out, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != wantCode || !bytes.Equal(want, out) {
			return sample{x, 0, fmt.Errorf("%s %.80s status %d bytes %d: %v", method, path, response.StatusCode, len(out), err)}
		}
		return sample{x, time.Since(x.when).Microseconds(), nil}
	}
	if r := do(req{0, time.Now()}); r.err != nil {
		t.Fatal(r.err)
	}
	in, out := make(chan req, 512), make(chan sample, 512)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for x := range in {
				out <- do(x)
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()
	opt := b4Opts()
	opt.TargetBytes = 40 << 20
	opt.RecompressRaw = true
	opt.MaxRewriteBytes = 128 << 20
	opt.Wait = 2 * time.Second
	if duty := os.Getenv("ZS_MA140_DUTY"); duty != "" {
		opt.DutyPercent, err = strconv.Atoi(duty)
		mustOK(t, err)
	}
	var first atomic.Int64
	begin := time.Now()
	old := testHook
	testHook = func(point string) {
		if point == hookPackRecordWritten && first.Load() == 0 {
			first.CompareAndSwap(0, time.Since(begin).Microseconds())
		}
	}
	defer func() { testHook = old }()
	go func() {
		defer close(in)
		if load == "idle" {
			return
		}
		for i := range 240 {
			step := time.Duration(i) * 600 * time.Microsecond
			if load == "mixed" {
				step = time.Duration(i/40)*24*time.Millisecond + time.Duration(i%40)*180*time.Microsecond
			}
			scheduled := begin.Add(step)
			if lag := time.Until(scheduled); lag > 0 {
				time.Sleep(lag)
			}
			in <- req{i, scheduled}
		}
	}()
	rep, err := store.maintainOnline(ctx, opt)
	bg := time.Since(begin)
	var lat []int64
	n := 0
	for sample := range out {
		if sample.err != nil {
			t.Fatal(sample.err)
		}
		n++
		if sample.when.Sub(begin) < 100*time.Millisecond {
			lat = append(lat, sample.us)
		}
	}
	mustOK(t, err)
	if rep.PacksWritten < 1 || rep.RecordsCopied < 128 || !rep.LiveSetOK || first.Load() <= 0 {
		t.Fatalf("maintenance missed the stage path: %+v first %d", rep, first.Load())
	}
	for i := range 12 {
		_, body, e := store.GetObject("online-test", fmt.Sprintf("data-%03d", i))
		if e != nil || !bytes.Equal(body, payload(i)) {
			t.Fatal("live object differs", i, e)
		}
	}
	if load == "mixed" {
		for i := 3; i < 240; i += 19 {
			_, body, e := store.GetObject("online-test", fmt.Sprintf("write-%03d", i))
			start := (i * 2719) % len(asset)
			want := asset[start:min(start+4096, len(asset))]
			if e != nil || !bytes.Equal(body, want) {
				t.Fatal("concurrent S3 put lost", i, e)
			}
		}
	}
	verify, e := store.Verify(true)
	mustOK(t, e)
	if !verify.OK() {
		t.Fatal("store verification failed", verify.Issues)
	}
	var packs []string
	mustOK(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && strings.HasSuffix(path, ".pack") {
			packs = append(packs, d.Name())
		}
		return nil
	}))
	sort.Strings(packs)
	token := sha256.Sum256([]byte(strings.Join(packs, "\n")))
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	p99 := int64(0)
	if len(lat) > 0 {
		p99 = lat[(99*len(lat)+99)/100-1]
	}
	fmt.Printf("ONLINE140\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\n",
		policy, load, opt.DutyPercent, bg.Microseconds(), first.Load(), rep.PacksWritten, rep.RecordsCopied, rep.BytesWritten,
		rep.PacksRetired, rep.PaceMicros, rep.YieldMicros, len(lat), p99, token)
	if load != "idle" && n != 240 {
		t.Fatal("foreground arrivals missing", n)
	}
}
