package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLR285SignedStructuredBaseGeometry(t *testing.T) {
	gi, paths := os.Getenv("MA522_DATA"), os.Getenv("MA550_DATA")
	if gi == "" || paths == "" {
		t.Fatal("require pinned native input sets")
	}
	for _, cfg := range []struct{ base, alt string }{
		{filepath.Join(gi, "gisette-dict-1024-snappy-v2.parquet"), filepath.Join(gi, "gisette-dict-1024-none-v2.parquet")},
		{filepath.Join(paths, "curl-paths-arrow.parquet"), filepath.Join(paths, "curl-paths-duckdb.parquet")},
	} {
		t.Run(filepath.Base(cfg.base), func(t *testing.T) {
			a, e := os.ReadFile(cfg.base)
			mustOK(t, e)
			alt, e := os.ReadFile(cfg.alt)
			mustOK(t, e)
			l := newAuthLab(t)
			l.put("base", a)
			h := sha256.Sum256(a)
			root, _, e := l.s.repConstructAt(l.man("base"), nil, nil, 0, true)
			mustOK(t, e)
			src := l.s.newRepSource(root.Descs, nil)
			call, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			src.close()
			mustOK(t, e)
			if call.Rep.Kind != repKindParquet || call.Rep.Size != int64(len(a)) {
				t.Fatal("wrong base kind")
			}
			ctx := context.Background()
			rec := &authRecord{SHA: h, Size: int64(len(a)), Gen: 1, Form: authFormRep, Root: root}
			_, _, e = l.s.authProveContext(ctx, rec, nil, 0)
			mustOK(t, e)
			mustOK(t, l.s.authPublish(rec))
			var tiled []byte
			for j := range 32 {
				at := int64((j*11)%32) * int64(len(a)-2048) / 32
				tiled = append(tiled, a[at:at+2048]...)
			}
			values := []struct {
				label string
				data  []byte
			}{{"adjacent", a[4096 : 4096+(64<<10)]}, {"tiled", tiled}, {"writer-control", alt}}
			creds := Credentials{AccessKeyID: "audit-fixture-key", SecretAccessKey: "ephemeral-local-test-only"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: defaultRegion}
			var mu sync.Mutex
			type visit struct{ off, n int64 }
			var seen []visit
			old := lr285ShapeObserver
			lr285ShapeObserver = func(id [32]byte, off, n int64) {
				mu.Lock()
				defer mu.Unlock()
				if id == root.Rep {
					seen = append(seen, visit{off, n})
				}
			}
			defer func() { lr285ShapeObserver = old }()
			fallback := l.s.auth.fallbacks.Load()
			ts := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
			defer ts.Close()
			var genuine int
			for _, v := range values {
				l.put(v.label, v.data)
				envelope, refs, e := xdEncode([]xdSrc{{h, a}}, v.data, 64<<10)
				mustOK(t, e)
				if len(refs) != 1 {
					t.Fatalf("expected one declared base: got %d", len(refs))
				}
				pieces, e := l.s.authWritePieces(ctx, envelope)
				mustOK(t, e)
				sum := sha256.Sum256(v.data)
				rr := &authRecord{SHA: sum, Size: int64(len(v.data)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
				_, _, e = l.s.authProveContext(ctx, rr, nil, 0)
				mustOK(t, e)
				mustOK(t, l.s.authPublish(rr))
				for _, n := range []int{1024, 4096, 8192, 16384} {
					var count, multi, zero, total, maxc, maxJump int
					for i := range 24 {
						off := (i * 104729) % (len(v.data) - n + 1)
						if i == 1 {
							off = len(v.data) - n
						}
						mu.Lock()
						seen = seen[:0]
						mu.Unlock()
						r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+v.label, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)})
						got, e := io.ReadAll(r.Body)
						r.Body.Close()
						mustOK(t, e)
						if r.StatusCode != http.StatusPartialContent || r.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", off, off+n-1, len(v.data)) || !bytes.Equal(got, v.data[off:off+n]) {
							t.Fatalf("exact signed byte range failed for %s off=%d n=%d", v.label, off, n)
						}
						mu.Lock()
						z := len(seen)
						total += z
						count++
						if z > 1 {
							multi++
						}
						if z == 0 {
							zero++
						}
						maxc = max(maxc, z)
						for j := 1; j < len(seen); j++ {
							gap := seen[j].off - (seen[j-1].off + seen[j-1].n)
							if gap < 0 {
								gap = -gap
							}
							maxJump = max(maxJump, int(gap))
						}
						mu.Unlock()
					}
					t.Logf("LR285 base=%s plan=%s sha=%x n=%d receipts=%d zero=%d multi=%d visits=%d maxVisits=%d maxGap=%d src=%x root=%x xdBytes=%d", filepath.Base(cfg.base), v.label, sum, n, count, zero, multi, total, maxc, maxJump, h, root.Rep, len(envelope))
					genuine += multi
				}
			}
			ts.Close()
			if l.s.auth.fallbacks.Load() != fallback {
				t.Fatal("unexpected authority probe fallback")
			}
			if genuine == 0 {
				t.Log("No observed multi-seek in this base fixture; retain as negative evidence.")
			}
		})
	}
}
