package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type r320arena struct {
	data []byte
	ends []uint32
}

func (a *r320arena) add(p string) error {
	if uint64(len(a.data))+uint64(len(p)) > uint64(^uint32(0)) {
		return fmt.Errorf("reference arena too large")
	}
	a.data = append(a.data, p...)
	a.ends = append(a.ends, uint32(len(a.data)))
	return nil
}
func (a *r320arena) at(i int) []byte {
	var start uint32
	if i > 0 {
		start = a.ends[i-1]
	}
	return a.data[start:a.ends[i]]
}

type r320cursor struct {
	a *r320arena
	i int
}

func (c *r320cursor) has(p string) bool {
	if p == restoreProgressName {
		return true
	}
	for c.i < len(c.a.ends) {
		row := c.a.at(c.i)
		if bytes.Equal(row, []byte(p)) {
			c.i++
			return true
		}
		d := inventoryPathCompare(row, []byte(p))
		if d > 0 {
			return false
		}
		c.i++
		if d == 0 {
			return true
		}
	}
	return false
}

// Sequential front coding is sufficient because the verified inventory and
// directory traversal share component order. No random access or second
// source read is needed.
type r320front struct {
	data []byte
	prev string
	rows int
}

func (f *r320front) add(p string) error {
	n := 0
	for n < min(len(f.prev), len(p)) && p[n] == f.prev[n] {
		n++
	}
	f.data = binary.AppendUvarint(f.data, uint64(n))
	f.data = binary.AppendUvarint(f.data, uint64(len(p)-n))
	f.data = append(f.data, p[n:]...)
	f.prev = p
	f.rows++
	return nil
}

type r320frontCursor struct {
	f     *r320front
	off   int
	row   []byte
	ready bool
}

func (c *r320frontCursor) next() bool {
	if c.off == len(c.f.data) {
		return false
	}
	p, n := binary.Uvarint(c.f.data[c.off:])
	if n <= 0 {
		panic("reference prefix")
	}
	c.off += n
	l, n := binary.Uvarint(c.f.data[c.off:])
	if n <= 0 {
		panic("reference suffix")
	}
	c.off += n
	if p > uint64(len(c.row)) || l > uint64(len(c.f.data)-c.off) {
		panic("reference row")
	}
	c.row = append(c.row[:int(p)], c.f.data[c.off:c.off+int(l)]...)
	c.off += int(l)
	c.ready = true
	return true
}
func (c *r320frontCursor) has(p string) bool {
	if p == restoreProgressName {
		return true
	}
	for c.ready || c.next() {
		if bytes.Equal(c.row, []byte(p)) {
			c.ready = false
			return true
		}
		if inventoryPathCompare(c.row, []byte(p)) > 0 {
			return false
		}
		c.ready = false
	}
	return false
}
func TestBacklogResume320(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{32, 4096, 16384} {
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
			original := map[string]bool{restoreProgressName: true}
			arena := &r320arena{}
			digest, _, e := readBackupInventory(inv, func(l backupInventoryLine) error { original[l.path] = true; return arena.add(l.path) })
			if e != nil || digest != expected || len(arena.ends)+1 != len(original) {
				t.Fatal("exact verified source", e)
			}
			// Ordinary unlisted staging entries used only to compare the walked membership decision.
			extras := []string{"resume-extra", "chunks/.extra-resume-file", "chunks/.extra-resume-dir", "zz-resume-extra"}
			for _, rel := range extras {
				p := filepath.Join(img, rel)
				if rel == "chunks/.extra-resume-dir" {
					if e = os.Mkdir(p, 0755); e != nil {
						t.Fatal(e)
					}
					if e = os.WriteFile(filepath.Join(p, "child"), []byte("unlisted"), 0600); e != nil {
						t.Fatal(e)
					}
				} else if e = os.WriteFile(p, []byte("unlisted"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			type decision struct {
				path string
				keep bool
			}
			var expectedWalk []decision
			var actual []string
			walk := func(has func(string) bool, record bool) error {
				i := 0
				return filepath.WalkDir(img, func(p string, d fs.DirEntry, e error) error {
					if e != nil || p == img {
						return e
					}
					rel, e := filepath.Rel(img, p)
					if e != nil {
						return e
					}
					rel = filepath.ToSlash(rel)
					keep := has(rel)
					if record {
						expectedWalk = append(expectedWalk, decision{rel, keep})
						actual = append(actual, rel)
					} else {
						if i >= len(expectedWalk) || expectedWalk[i] != (decision{rel, keep}) {
							t.Fatal("walk decision mismatch", i, rel, keep)
						}
						i++
					}
					if !keep && d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				})
			}
			if e = walk(func(p string) bool { return original[p] }, true); e != nil {
				t.Fatal(e)
			}
			c := r320cursor{a: arena}
			if e = walk(c.has, false); e != nil {
				t.Fatal(e)
			}
			for i := 1; i < len(actual); i++ {
				if backupPathCompare(actual[i-1], actual[i]) >= 0 {
					t.Fatal("walk order")
				}
			}
			t.Logf("objects=%d actual_files=%d paths=%d decisions=%d arena_bytes=%d offsets_bytes=%d inventory=%d sha=%x", n, st.Files, len(arena.ends), len(actual), len(arena.data), 4*len(arena.ends), sz, expected)
			for round := 0; round < 3; round++ {
				for which := 0; which < 3; which++ {
					arm := (round + which) % 3
					runtime.GC()
					var a, b, z runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var stock map[string]bool
					var ar *r320arena
					var fr *r320front
					switch arm {
					case 0:
						stock = map[string]bool{restoreProgressName: true}
					case 1:
						ar = &r320arena{data: make([]byte, 0, int(sz)/2), ends: make([]uint32, 0, int(sz)/64)}
					case 2:
						fr = &r320front{data: make([]byte, 0, int(sz)/3)}
					}
					h, _, e := readBackupInventory(inv, func(l backupInventoryLine) error {
						switch arm {
						case 1:
							return ar.add(l.path)
						case 2:
							return fr.add(l.path)
						default:
							stock[l.path] = true
							return nil
						}
					})
					if e != nil || h != expected {
						t.Fatal("verified input", e)
					}
					dur := time.Since(at)
					runtime.ReadMemStats(&b)
					runtime.GC()
					runtime.ReadMemStats(&z)
					if fr != nil && fr.rows != len(arena.ends) {
						t.Fatal("exact front count")
					}
					at = time.Now()
					for j := 0; j < 16; j++ {
						cur := r320cursor{a: ar}
						fc := r320frontCursor{f: fr}
						for i, p := range actual {
							var ok bool
							switch arm {
							case 1:
								ok = cur.has(p)
							case 2:
								ok = fc.has(p)
							default:
								ok = stock[p]
							}
							if ok != expectedWalk[i].keep {
								t.Fatal("ordered decisions", arm, i, p)
							}
						}
					}
					query := time.Since(at)
					at = time.Now()
					switch arm {
					case 1:
						cur := r320cursor{a: ar}
						e = walk(cur.has, false)
					case 2:
						cur := r320frontCursor{f: fr}
						e = walk(cur.has, false)
					default:
						e = walk(func(p string) bool { return stock[p] }, false)
					}
					walktime := time.Since(at)
					if e != nil {
						t.Fatal(e)
					}
					var width, capacity int
					if ar != nil {
						width = len(ar.data) + 4*len(ar.ends)
						capacity = cap(ar.data) + 4*cap(ar.ends)
					} else if fr != nil {
						width = len(fr.data)
						capacity = cap(fr.data)
					}
					runtime.KeepAlive(stock)
					runtime.KeepAlive(ar)
					runtime.KeepAlive(fr)
					t.Logf("objects=%d round=%d arm=%d build=%s query16=%s actual_walk=%s alloc=%d live_delta=%d representation_bytes=%d capacity=%d", n, round, arm, dur, query, walktime, b.TotalAlloc-a.TotalAlloc, int64(z.HeapAlloc)-int64(a.HeapAlloc), width, capacity)
				}
			}
			for _, rel := range extras {
				if e = os.RemoveAll(filepath.Join(img, rel)); e != nil {
					t.Fatal(e)
				}
			}
			if e = checkBackupImage(art, hex.EncodeToString(expected[:]), sz, nil); e != nil {
				t.Fatal(e)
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
				got, e := s.readServedRange(m, 0, int64(len(want)))
				if e != nil || !bytes.Equal(got, want) {
					t.Fatal("full restored", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep", e, v.Issues)
			}
		})
	}
}
