package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma2945Footprint struct {
	Legacy, Group, Directories int64
	Files, Groups              int
}

func ma2945Usage(t *testing.T, root string) ma2945Footprint {
	t.Helper()
	var r ma2945Footprint
	e := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("missing ext4 block accounting for %s", path)
		}
		n := int64(st.Blocks) * 512
		if d.IsDir() {
			r.Directories += n
			return nil
		}
		if strings.HasSuffix(path, ".body") {
			r.Legacy += n
			r.Files++
		}
		if strings.HasSuffix(path, agSuffix) {
			r.Group += n
			r.Groups++
		}
		return nil
	})
	mustOK(t, e)
	return r
}

func TestMA2945NativeIncrementalHeadroom(t *testing.T) {
	t.Cleanup(func() { ma2945Mode.Store(0); ma2945Abort.Store(false) })
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "batch-headroom-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 || !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("needs native ext4 grouping")
	}
	const sharedN = 96
	shared := genRandomBytes(294200, 128)
	key := func(i int) string { return fmt.Sprintf("objects/%07d", i) }
	for _, cfg := range []struct {
		name      string
		n, repeat int
	}{{"compact", 12288, 0}, {"many-piece", 2048, sharedN}} {
		t.Run(cfg.name, func(t *testing.T) {
			root := filepath.Join(dir, cfg.name)
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("audit"))
			body := func(i int) []byte {
				return append(genRandomBytes(int64(29420000+i), 128), bytes.Repeat(shared, cfg.repeat)...)
			}
			var sharedID [32]byte
			if cfg.repeat != 0 {
				sharedID, e = s.casWrite(shared)
				mustOK(t, e)
			}
			ids := make([][32]byte, cfg.n)
			for i := range cfg.n {
				b := body(i)
				_, e := s.PutObject("audit", key(i), b, "application/octet-stream", nil)
				mustOK(t, e)
				prefix, e := s.casWrite(b[:128])
				mustOK(t, e)
				ps := []authPiece{{SHA: prefix, Len: 128}}
				for j := 0; j < cfg.repeat; j++ {
					ps = append(ps, authPiece{SHA: sharedID, Len: 128})
				}
				r := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Form: authFormPin, Gen: 1, Pieces: ps}
				ids[i] = r.SHA
				if i == 0 {
					mustOK(t, s.authPublish(r))
					mustOK(t, s.authRetireMany([][32]byte{r.SHA}, false))
				}
				blob, e := r.marshal()
				mustOK(t, e)
				f := s.authPath(r.SHA)
				mustOK(t, os.MkdirAll(filepath.Dir(f), 0755))
				mustOK(t, os.WriteFile(f, blob, 0644))
			}
			s.sealSegments()
			readExact := func(v *Store) {
				svr, signer := newTestServerAndSignerFor(t, v)
				for j := range 24 {
					i := (j*511 + 79) % cfg.n
					if j == 0 {
						i = 0
					}
					want := body(i)
					q, p, args := mustAuthTestRequest("GET", "/audit/"+key(i), nil)
					beg, end := 7, 71
					if cfg.repeat > 0 && j%2 == 1 {
						beg, end = 109, 183
					}
					q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", beg, end-1))
					signTestRequest(t, q, signer, p, args, nil, time.Now(), nil)
					r := httptest.NewRecorder()
					svr.ServeHTTP(r, q)
					if r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), want[beg:end]) {
						t.Fatal("native signed data changed", i, r.Code)
					}
				}
			}
			readExact(s)
			authdir := s.authDir()
			mustOK(t, s.Close())
			seed := filepath.Join(dir, "seed-"+cfg.name)
			mustOK(t, os.CopyFS(seed, os.DirFS(authdir)))
			var baseline string
			var worstStock int64
			var stockSyncs int
			restore := func() *Store {
				mustOK(t, os.RemoveAll(authdir))
				mustOK(t, os.CopyFS(authdir, os.DirFS(seed)))
				v, e := OpenStore(root)
				mustOK(t, e)
				return v
			}
			assertEnd := func(v *Store, stock string) {
				if stock != hashTree(t, v.agDir()) {
					t.Fatal("packed authority bytes changed", cfg.name)
				}
				m := ma2945Usage(t, v.authDir())
				if m.Files != 0 {
					t.Fatal("legacy files remain after normal convergence", cfg.name, m)
				}
				for i, id := range ids {
					h, e := v.authLoad(id)
					mustOK(t, e)
					if i == 0 {
						if h != nil {
							t.Fatal("retired digest became live")
						}
					} else if h == nil || len(h.Pieces) != cfg.repeat+1 || h.Size != int64(len(body(i))) {
						t.Fatal("record shape changed", cfg.name, i)
					}
				}
				readExact(v)
			}
			totalBytes := func(f ma2945Footprint) int64 { return f.Legacy + f.Group + f.Directories }
			for mode := range 3 {
				v := restore()
				ma2945Mode.Store(uint32(mode))
				ma2945DirSyncs.Store(0)
				before := ma2945Usage(t, v.authDir())
				peak := totalBytes(before)
				var syncs int
				x := testHook
				testHook = func(k string) {
					if k == hookAGSynced {
						syncs++
						peak = max(peak, totalBytes(ma2945Usage(t, v.authDir())))
					}
				}
				r, e := func() (AGReport, error) { defer func() { testHook = x }(); return v.agCompact(true) }()
				mustOK(t, e)
				mustOK(t, v.Close())
				v, e = OpenStore(root)
				mustOK(t, e)
				if mode == 0 {
					baseline = hashTree(t, v.agDir())
					worstStock = peak - totalBytes(before)
					stockSyncs = syncs
				}
				if syncs < 2 || syncs != stockSyncs || r.Regrouped != cfg.n-1 || r.LegacyUnlinked != 1 {
					t.Fatal("wrong actual grouping/alignment", cfg.name, mode, r, syncs)
				}
				assertEnd(v, baseline)
				t.Logf("MA2945 ext4 lane=%s arm=%d initial=%d peak_extra=%d final=%d group_syncs=%d dir_syncs=%d", cfg.name, mode, totalBytes(before), peak-totalBytes(before), totalBytes(ma2945Usage(t, v.authDir())), syncs, ma2945DirSyncs.Load())
				if mode > 0 && peak-totalBytes(before) > worstStock {
					t.Fatal("candidate had more peak authority blocks", cfg.name, mode, peak-totalBytes(before), worstStock)
				}
				mustOK(t, v.Close())
			}
			for mode := 1; mode <= 2; mode++ {
				v := restore()
				ma2945Mode.Store(uint32(mode))
				ma2945Abort.Store(true)
				_, e := v.agCompact(true)
				ma2945Abort.Store(false)
				if !errors.Is(e, errMA2945Batch) {
					t.Fatal("ordinary batch interruption did not fire", cfg.name, mode, e)
				}
				readExact(v) // the warmed handle keeps serving the same bodies before reopening
				mustOK(t, v.Close())
				v, e = OpenStore(root)
				mustOK(t, e)
				f := ma2945Usage(t, v.authDir())
				if f.Files <= 0 || f.Files >= cfg.n {
					t.Fatal("did not preserve real mixed old/new recovery", cfg.name, mode, f)
				}
				readExact(v)
				_, e = v.agCompact(true)
				mustOK(t, e)
				mustOK(t, v.Close())
				v, e = OpenStore(root)
				mustOK(t, e)
				assertEnd(v, baseline)
				mustOK(t, v.Close())
			}
			for pair := range 5 {
				for order := range 3 {
					v := restore()
					mode := (pair + order) % 3
					ma2945Mode.Store(uint32(mode))
					ma2945DirSyncs.Store(0)
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c, w := df72CPU(), time.Now()
					r, e := v.agCompact(true)
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&b)
					mustOK(t, e)
					if hashTree(t, v.agDir()) != baseline || r.Regrouped != cfg.n-1 || r.LegacyUnlinked != 1 {
						t.Fatal("timed output differed", cfg.name, mode, r)
					}
					mustOK(t, v.Close())
					t.Logf("MA2945 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d dirsync=%d", cfg.name, pair, mode, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, ma2945DirSyncs.Load())
				}
			}
		})
	}
	t.Log("MA2945 complete signed=480")
}
