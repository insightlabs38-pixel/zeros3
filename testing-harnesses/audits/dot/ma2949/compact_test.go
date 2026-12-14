package main

import (
	"bytes"
	"crypto/sha256"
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

type ma2949Footprint struct {
	Legacy, Group, Directories int64
	Files, Groups              int
}

func ma2949Usage(t *testing.T, root string) ma2949Footprint {
	t.Helper()
	var r ma2949Footprint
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

func TestMA2949BoundedLegacyReads(t *testing.T) {
	t.Cleanup(func() { ma2949Reuse.Store(false) })
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "legacy-read-scratch-ext4.")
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
			authdir := s.authDir()
			mustOK(t, s.Close())
			seed := filepath.Join(dir, "seed-"+cfg.name)
			mustOK(t, os.CopyFS(seed, os.DirFS(authdir)))
			baseLegacy := ma2949Usage(t, seed)
			if baseLegacy.Files != cfg.n {
				t.Fatal("fixture missing legacy authority files", cfg.name, baseLegacy)
			}
			var baseline string
			var final ma2949Footprint
			for pair := range 7 {
				for order := range 2 {
					mustOK(t, os.RemoveAll(authdir))
					mustOK(t, os.CopyFS(authdir, os.DirFS(seed)))
					v, e := OpenStore(root)
					mustOK(t, e)
					mode := (pair + order) % 2
					ma2949Reuse.Store(mode == 1)
					runtime.GC()
					var u, z runtime.MemStats
					runtime.ReadMemStats(&u)
					c, w := df72CPU(), time.Now()
					r, e := v.agCompact(true)
					wall, cpu := time.Since(w), df72CPU()-c
					runtime.ReadMemStats(&z)
					mustOK(t, e)
					p := ma2949Usage(t, v.authDir())
					tree := hashTree(t, v.agDir())
					if pair == 0 && order == 0 {
						baseline, final = tree, p
					}
					if r.Regrouped != cfg.n-1 || r.LegacyUnlinked != 1 || p != final || p.Files != 0 || tree != baseline {
						t.Fatal("legacy headroom, report or group bytes changed", cfg.name, mode, r, p, final)
					}
					if pair == 0 {
						mustOK(t, v.Close())
						v, e = OpenStore(root)
						mustOK(t, e)
						readExact(v)
						for i, id := range ids {
							got, e := v.authLoad(id)
							mustOK(t, e)
							if i == 0 {
								if got != nil {
									t.Fatal("retired legacy record resurfaced")
								}
							} else if got == nil || len(got.Pieces) != cfg.repeat+1 || got.Size != int64(len(body(i))) {
								t.Fatal("changed authority record", i)
							}
						}
					}
					mustOK(t, v.Close())
					t.Logf("MA2949 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", cfg.name, pair, []string{"stock", "scratch"}[mode], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-u.TotalAlloc, z.Mallocs-u.Mallocs)
				}
			}
		})
	}
	t.Log("MA2949 complete signed=96")
}
