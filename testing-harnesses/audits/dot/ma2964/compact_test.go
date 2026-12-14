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
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma2955Footprint struct {
	Legacy, Group, Directories int64
	Files, Groups              int
}

func ma2955Usage(t *testing.T, root string) ma2955Footprint {
	t.Helper()
	var r ma2955Footprint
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

func TestMA2964OrdinaryRegroup(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "legacy-two-pass-ext4.")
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
	}{{"tiny2048", 2048, 0}, {"wide4096", 4096, sharedN}} {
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
			physicalRecordBytes := 0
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
				physicalRecordBytes += len(blob)
				old, e1 := ma2959OriginalDecode(blob)
				own, e2 := unmarshalAuthRecord(blob)
				var validation authRecord
				e3 := decodeAuthRecord(blob, &validation, false)
				if e1 != nil || e2 != nil || e3 != nil || !reflect.DeepEqual(old, own) || validation.SHA != r.SHA {
					t.Fatalf("canonical decoder mismatch %d: %v %v %v", i, e1, e2, e3)
				}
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
			var ref AGReport
			var exactTree string
			var finals ma2955Footprint
			for pair := -1; pair < 5; pair++ {
				for order := range 4 {
					mode := 0
					if pair < 0 {
						mode = order
					} else {
						mode = (pair + order) % 4
					}
					ma2955Bounded.Store(false)
					ma2956Direct.Store(false)
					ma2961Reuse.Store(mode >= 2)
					ma2959Check.Store(mode%2 == 1)
					mustOK(t, os.RemoveAll(authdir))
					mustOK(t, os.CopyFS(authdir, os.DirFS(seed)))
					v, e := OpenStore(root)
					mustOK(t, e)
					h := testHook
					var before, peak, after runtime.MemStats
					var count, syncs int
					runtime.GC()
					runtime.ReadMemStats(&before)
					peak = before
					testHook = func(k string) {
						if k != hookAGSynced {
							return
						}
						syncs++
						if pair < 0 && (syncs == 1 || syncs%4 == 0) {
							var m runtime.MemStats
							runtime.GC()
							runtime.ReadMemStats(&m)
							if m.HeapAlloc > peak.HeapAlloc {
								peak = m
							}
							count++
						}
					}
					start, c := time.Now(), df72CPU()
					r, e := func() (AGReport, error) { defer func() { testHook = h }(); return v.agCompact(true) }()
					wall, cpu := time.Since(start), df72CPU()-c
					runtime.ReadMemStats(&after)
					mustOK(t, e)
					tree := hashTree(t, v.agDir())
					p := ma2955Usage(t, v.authDir())
					if pair < 0 && mode == 0 {
						exactTree, ref, finals = tree, r, p
					}
					if !reflect.DeepEqual(ref, r) || tree != exactTree || p != finals || p.Files != 0 || r.Regrouped != cfg.n-1 || r.LegacyUnlinked != 1 {
						t.Fatal("two-pass altered durable state", cfg.name, mode, p, r)
					}
					mustOK(t, v.Close())
					if pair == 0 {
						v, e = OpenStore(root)
						mustOK(t, e)
						readExact(v)
						for i, id := range ids {
							got, e := v.authLoad(id)
							mustOK(t, e)
							if i == 0 {
								if got != nil {
									t.Fatal("retirement changed")
								}
							} else if got == nil || len(got.Pieces) != cfg.repeat+1 {
								t.Fatal("authority pieces changed", i)
							}
						}
						mustOK(t, v.Close())
					}
					if pair < 0 {
						t.Logf("MA2964 heap lane=%s arm=%d serialized=%d baseline=%d sampled_high=%d delta=%d samples=%d syncs=%d", cfg.name, mode, physicalRecordBytes, before.HeapAlloc, peak.HeapAlloc, peak.HeapAlloc-before.HeapAlloc, count, syncs)
					} else {
						t.Logf("MA2964 lane=%s pair=%d arm=%d cpu=%d wall=%d alloc=%d mallocs=%d syncs=%d gc=%d pause=%d", cfg.name, pair, mode, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs, syncs, after.NumGC-before.NumGC, after.PauseTotalNs-before.PauseTotalNs)
					}
				}
			}
		})
	}
	ma2955Bounded.Store(false)
	ma2959Check.Store(false)
	ma2961Reuse.Store(false)
	t.Log("MA2964 complete signed=192")
}
