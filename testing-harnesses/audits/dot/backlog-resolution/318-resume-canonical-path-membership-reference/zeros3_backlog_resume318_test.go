package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Test-only exact compact membership, not an inventory trust mechanism.
// Canonical sharded chunk paths are injective in their full binary digest.
type r318set struct {
	chunks map[[32]byte]struct{}
	other  map[string]bool
}

func r318chunk(p string) (out [32]byte, ok bool) {
	if len(p) != 77 || !strings.HasPrefix(p, "chunks/") || p[9] != '/' || p[12] != '/' || p[7:9] != p[13:15] || p[10:12] != p[15:17] {
		return out, false
	}
	for _, c := range []byte(p[13:]) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return out, false
		}
	}
	n, e := hex.Decode(out[:], []byte(p[13:]))
	return out, e == nil && n == 32
}
func (s *r318set) add(p string) {
	if k, ok := r318chunk(p); ok {
		if s.chunks == nil {
			s.chunks = map[[32]byte]struct{}{}
		}
		s.chunks[k] = struct{}{}
	} else {
		s.other[p] = true
	}
}
func (s *r318set) has(p string) bool {
	if k, ok := r318chunk(p); ok {
		_, yes := s.chunks[k]
		return yes
	}
	return s.other[p]
}
func r318Payload(raw []byte, i int) []byte {
	p := i * 7919 % (len(raw) - 1024)
	return raw[p : p+256+i%512]
}
func TestBacklogResume318(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{32, 1024, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			tmp := t.TempDir()
			src := filepath.Join(tmp, "source")
			art := filepath.Join(tmp, "artifact")
			img := filepath.Join(art, backupImageDir)
			if e := os.Mkdir(art, 0755); e != nil {
				t.Fatal(e)
			}
			s, e := openStoreWith(src, true, true, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < n; i++ {
				b := r318Payload(raw, i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), sink: looseSink{s.newCASBatch()}})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			inv := filepath.Join(art, backupInventoryName)
			f, e := os.Create(inv)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteString(backupInventoryHeader); e != nil {
				t.Fatal(e)
			}
			st, e := captureStore(src, img, f, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			expected, sz, e := readBackupInventory(inv, nil)
			if e != nil {
				t.Fatal(e)
			}
			if e = checkBackupImage(art, hex.EncodeToString(expected[:]), sz, nil); e != nil {
				t.Fatal(e)
			}
			var paths []string
			q := map[string]bool{restoreProgressName: true}
			ref := &r318set{other: map[string]bool{restoreProgressName: true}}
			ss, _, e := readBackupInventory(inv, func(l backupInventoryLine) error {
				q[l.path] = true
				ref.add(l.path)
				paths = append(paths, l.path)
				return nil
			})
			if e != nil || ss != expected {
				t.Fatal("inventory identity", e)
			}
			if len(ref.chunks) == 0 {
				t.Fatal("actual chunk paths absent")
			}
			if len(ref.chunks)+len(ref.other) != len(q) {
				t.Fatal("member count mismatch")
			}
			for _, p := range paths {
				if !q[p] || !ref.has(p) {
					t.Fatal("exact member", p)
				}
			}
			// The same exact ordinary directory walk, no deletion or change to trust/verification ordering.
			var walks int
			e = filepath.WalkDir(img, func(p string, d fs.DirEntry, e error) error {
				if e != nil || p == img {
					return e
				}
				rel, e := filepath.Rel(img, p)
				if e != nil {
					return e
				}
				rel = filepath.ToSlash(rel)
				if q[rel] != ref.has(rel) {
					t.Fatal("walk member", rel)
				}
				walks++
				return nil
			})
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 128; i++ {
				u := sha256.Sum256([]byte(fmt.Sprintf("unrelated logical path %d", i)))
				h := hex.EncodeToString(u[:])
				p := "chunks/" + h[:2] + "/" + h[2:4] + "/" + h
				if q[p] != ref.has(p) {
					t.Fatal("ordinary miss")
				}
			}
			t.Logf("objects=%d actual_files=%d paths=%d canonical_chunks=%d fallback=%d walked=%d inventory=%d sha=%x", n, st.Files, len(paths), len(ref.chunks), len(ref.other), walks, sz, expected)
			for round := 0; round < 3; round++ {
				for arm := 0; arm < 2; arm++ {
					compact := (round+arm)%2 != 0
					runtime.GC()
					var a, b, c runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var stock map[string]bool
					var candidate *r318set
					if compact {
						candidate = &r318set{other: map[string]bool{restoreProgressName: true}}
					} else {
						stock = map[string]bool{restoreProgressName: true}
					}
					digest, _, e := readBackupInventory(inv, func(l backupInventoryLine) error {
						if compact {
							candidate.add(l.path)
						} else {
							stock[l.path] = true
						}
						return nil
					})
					if e != nil || digest != expected {
						t.Fatal("identical input")
					}
					build := time.Since(at)
					runtime.ReadMemStats(&b)
					runtime.GC()
					runtime.ReadMemStats(&c)
					at = time.Now()
					for i := 0; i < 16; i++ {
						for _, p := range paths {
							if compact {
								if !candidate.has(p) {
									t.Fatal("member")
								}
							} else if !stock[p] {
								t.Fatal("member")
							}
						}
					}
					query := time.Since(at)
					runtime.KeepAlive(candidate)
					runtime.KeepAlive(stock)
					t.Logf("objects=%d round=%d compact=%t build=%s lookup16=%s allocated=%d live_delta=%d mallocs=%d", n, round, compact, build, query, b.TotalAlloc-a.TotalAlloc, int64(c.HeapAlloc)-int64(a.HeapAlloc), b.Mallocs-a.Mallocs)
				}
			}
			s, e = OpenStore(img)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for i := 0; i < n; i++ {
				_, m, e := s.headServed("b", fmt.Sprint(i))
				if e != nil {
					t.Fatal(e)
				}
				want := r318Payload(raw, i)
				b, e := s.readServedRange(m, 0, int64(len(want)))
				if e != nil || !bytes.Equal(b, want) {
					t.Fatal("native restored", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
