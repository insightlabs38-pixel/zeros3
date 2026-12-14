package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma2942Footprint struct {
	Legacy, Group, Directories int64
	Files, Groups              int
}

func ma2942Usage(t *testing.T, root string) ma2942Footprint {
	t.Helper()
	var r ma2942Footprint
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

func TestMA2942LegacyMigrationHeadroom(t *testing.T) {
	dir, e := os.MkdirTemp(filepath.Join("..", "tmp"), "legacy-headroom-ext4.")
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
			before := ma2942Usage(t, s.authDir())
			var peak ma2942Footprint
			var peakFound bool
			var syncs int
			old := testHook
			testHook = func(phase string) {
				if phase == hookAGSynced {
					syncs++
				}
				if phase == hookAGBeforeFileDel && !peakFound {
					peak = ma2942Usage(t, s.authDir())
					peakFound = true
				}
			}
			r, e := func() (AGReport, error) { defer func() { testHook = old }(); return s.agCompact(true) }()
			mustOK(t, e)
			mustOK(t, s.Close())
			v, e := OpenStore(root)
			mustOK(t, e)
			defer v.Close()
			readExact(v)
			for i, id := range ids {
				h, e := v.authLoad(id)
				mustOK(t, e)
				if i == 0 {
					if h != nil {
						t.Fatal("tomb-shadowed legacy became live", hex.EncodeToString(id[:]))
					}
				} else if h == nil || len(h.Pieces) != cfg.repeat+1 || h.Size != int64(len(body(i))) {
					t.Fatal("wrong migrated authority shape", i)
				} else {
					prefix := sha256.Sum256(body(i)[:128])
					for j, piece := range h.Pieces {
						want := sharedID
						if j == 0 {
							want = prefix
						}
						if piece.SHA != want || piece.Len != 128 {
							t.Fatal("migrated piece changed", i, j)
						}
					}
				}
			}
			after := ma2942Usage(t, v.authDir())
			if !peakFound || syncs < 2 || before.Files != cfg.n || after.Files != 0 || peak.Files != before.Files || r.Regrouped != cfg.n-1 || r.LegacyUnlinked != 1 || peak.Group <= before.Group || after.Group == 0 {
				t.Fatalf("did not reach native full co-residency sync point: pre=%+v peak=%+v post=%+v report=%+v syncs=%d", before, peak, after, r, syncs)
			}
			t.Logf("MA2942 lane=%s before=%+v before_first_unlink=%+v reopened=%+v headroom_bytes=%d syncs=%d signed=48", cfg.name, before, peak, after, peak.Legacy+peak.Group+peak.Directories-before.Legacy-before.Group-before.Directories, syncs)
		})
	}
	t.Log("MA2942 complete signed=96")
}
