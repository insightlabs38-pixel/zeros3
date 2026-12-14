package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma2928Body(i int) []byte {
	var b [128]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(i))
	for k := 8; k < len(b); k++ {
		b[k] = byte((i*13 + k*19) & 255)
	}
	return b[:]
}
func TestMA2928NativeRegroup(t *testing.T) {
	const n = 24000
	const loose = 32
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "regroup-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &fs))
	if fs.Type != 0xef53 || !agWanted || agTargetBytes != 1<<20 {
		t.Fatal("default grouping and ext4 required")
	}
	root := filepath.Join(dir, "store")
	owner, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, owner.CreateBucket("audit"))
	rec := make([]authRecord, n+loose)
	for i := range rec {
		b := ma2928Body(i)
		key := fmt.Sprintf("o/%07d", i)
		_, e := owner.PutObject("audit", key, b, "application/octet-stream", nil)
		mustOK(t, e)
		cur, _, e := owner.HeadObject("audit", key)
		mustOK(t, e)
		m, e := owner.readVerifiedManifest(cur.manifestUUID, cur.manifestSHA256)
		mustOK(t, e)
		pieces, e := chunkPieces(m)
		mustOK(t, e)
		rec[i] = authRecord{SHA: sha256.Sum256(b), Form: authFormPin, Size: m.TotalLength, Gen: 1, Pieces: pieces}
		if i < n {
			mustOK(t, owner.authPublish(&rec[i]))
		}
	}
	authdir, groupdir := owner.authDir(), owner.agDir()
	mustOK(t, owner.Close())
	grouped := filepath.Join(dir, "grouped-seed")
	mustOK(t, os.CopyFS(grouped, os.DirFS(authdir)))
	makeLoose := func(dest string, i int) {
		r := &rec[i]
		h := fmt.Sprintf("%x", r.SHA)
		base := filepath.Join(dest, h[:2])
		mustOK(t, os.MkdirAll(base, 0755))
		b, e := r.marshal()
		mustOK(t, e)
		mustOK(t, os.WriteFile(filepath.Join(base, h+".body"), b, 0644))
	}
	const dense = 8192
	var signed int
	for _, cohort := range []struct {
		name           string
		stale, movable int
	}{
		{"empty", 0, 0}, {"sparse", 64, loose}, {"dense", dense, loose},
	} {
		seed := filepath.Join(dir, "seed-"+cohort.name)
		mustOK(t, os.CopyFS(seed, os.DirFS(grouped)))
		for i := range cohort.stale {
			makeLoose(seed, i)
		}
		for i := range cohort.movable {
			makeLoose(seed, n+i)
		}
		tree := ma2928NestedTree(t, seed)
		var want AGReport
		var wantGroup string
		for pair := range 1 {
			for order := range 1 {
				arm := "selective"
				mustOK(t, os.RemoveAll(authdir))
				mustOK(t, os.CopyFS(authdir, os.DirFS(seed)))
				if ma2928NestedTree(t, authdir) != tree {
					t.Fatal("restored legacy/group fixture drift", cohort.name)
				}
				s, e := OpenStore(root)
				mustOK(t, e)
				mustOK(t, s.agRefresh())
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				c, w := df72CPU(), time.Now()
				state, e := s.agCompact(true)
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if state.Regrouped != cohort.movable || state.LegacyUnlinked != cohort.stale || state.Compacted != 0 {
					t.Fatal("unexpected native grouping decisions", cohort.name, state)
				}
				output := hashTree(t, groupdir)
				if pair == 0 && order == 0 {
					want, wantGroup = state, output
				} else if !reflect.DeepEqual(want, state) || output != wantGroup {
					t.Fatal("different group migration", cohort.name, state, want, output, wantGroup)
				}
				if pair < 2 {
					files, e := s.authLegacyFiles()
					mustOK(t, e)
					if len(files) != 0 {
						t.Fatal("expected complete native regroup", len(files))
					}
					svr, signer := newTestServerAndSignerFor(t, s)
					for i := range 24 {
						k := (i*501 + 17) % n
						if cohort.movable > 0 && i%2 == 0 {
							k = n + i%cohort.movable
						}
						req, p, q := mustAuthTestRequest("GET", fmt.Sprintf("/audit/o/%07d", k), nil)
						req.Header.Set("Range", "bytes=7-70")
						signTestRequest(t, req, signer, p, q, nil, time.Now(), nil)
						r := httptest.NewRecorder()
						svr.ServeHTTP(r, req)
						record, e := s.authLoad(rec[k].SHA)
						mustOK(t, e)
						if record == nil || record.Gen != 1 || r.Code != http.StatusPartialContent || !bytes.Equal(r.Body.Bytes(), ma2928Body(k)[7:71]) {
							t.Fatal("bad exact migrated survivor", cohort.name, k, r.Code)
						}
						signed++
					}
				}
				mustOK(t, s.Close())
				t.Logf("MA2928 lane=%s pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", cohort.name, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
		t.Logf("MA2928 exact lane=%s regrouped=%d stale-unlinked=%d tree=%s", cohort.name, want.Regrouped, want.LegacyUnlinked, wantGroup)
	}
	t.Logf("MA2928 complete exact signed=%d", signed)
}

func ma2928NestedTree(t *testing.T, root string) string {
	h := sha256.New()
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		f, err := tree.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		fmt.Fprintf(h, "%s\x00", name)
		_, err = io.Copy(h, f)
		if err != nil {
			return err
		}
		_, err = h.Write([]byte{0})
		return err
	})
	mustOK(t, err)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestMA2928RegroupTomb(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "tomb-regroup-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	body := ma2928Body(88)
	_, e = s.PutObject("audit", "x", body, "application/octet-stream", nil)
	mustOK(t, e)
	v, _, e := s.HeadObject("audit", "x")
	mustOK(t, e)
	manifest, e := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
	mustOK(t, e)
	parts, e := chunkPieces(manifest)
	mustOK(t, e)
	pin := &authRecord{SHA: sha256.Sum256(body), Form: authFormPin, Gen: 1, Size: int64(len(body)), Pieces: parts}
	mustOK(t, s.authPublish(pin))
	mustOK(t, s.authRetireMany([][32]byte{pin.SHA}, false))
	old, e := pin.marshal()
	mustOK(t, e)
	p := s.authPath(pin.SHA)
	mustOK(t, os.MkdirAll(filepath.Dir(p), 0755))
	mustOK(t, os.WriteFile(p, old, 0644))
	seed := hashTree(t, s.agDir())
	var summary AGReport
	s.auth.pubMu.Lock()
	e = s.agRegroupLocked(&summary)
	s.auth.pubMu.Unlock()
	mustOK(t, e)
	if summary.Regrouped != 0 || summary.LegacyUnlinked != 1 || hashTree(t, s.agDir()) != seed {
		t.Fatal("regroup changed tomb decision", summary)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("obsolete loose record retained", e)
	}
	r, e := s.authLoad(pin.SHA)
	mustOK(t, e)
	if r != nil {
		t.Fatal("regroup resurrected a retired record")
	}
}
