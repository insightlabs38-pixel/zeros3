package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type lr804Plan struct {
	Family, Mode, Policy string
	Expected             int64
	Rewrites             int64
	PackTouches          int `json:"pack_touches"`
	Packs                [][]string
	Versions             []int
}
type lr804Root struct {
	refs [][32]byte
	want [32]byte
	n    int
}

func lr804Input(t *testing.T, dir, family, mode string, need map[[32]byte][]byte) (roots [6][]lr804Root) {
	t.Helper()
	for i := range roots {
		var source string
		if family == "curl" {
			source = filepath.Join(dir, "lr737", "fixture", fmt.Sprintf("curl-8.%d.0.tar.gz", i+19))
		} else {
			source = filepath.Join(dir, "lr803", "fixture", fmt.Sprintf("libarchive-3.8.%d.tar.gz", i+4))
		}
		input := lr803Bytes(t, source, mode != "false")
		emit := func(data []byte) {
			x := lr804Root{want: sha256.Sum256(data), n: len(data)}
			for at := 0; at < len(data); {
				cut := at + findCDCBoundary(data[at:])
				if cut <= at || cut > len(data) {
					t.Fatal("invalid chunk", at, cut)
				}
				v := data[at:cut]
				k := sha256.Sum256(v)
				if old, ok := need[k]; ok && old == nil {
					need[k] = bytes.Clone(v)
				}
				x.refs = append(x.refs, k)
				at = cut
			}
			roots[i] = append(roots[i], x)
		}
		if mode != "tree" {
			emit(input)
			continue
		}
		tr := tar.NewReader(bytes.NewReader(input))
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg || h.Size <= 0 {
				continue
			}
			raw, e := io.ReadAll(tr)
			if e != nil || int64(len(raw)) != h.Size {
				t.Fatal(h.Name, e)
			}
			emit(raw)
		}
	}
	return
}

// Estimates only contiguous full blocks of dead records. No data is
// discarded: doing so would invalidate the current immutable pack hash.
func lr804DeadExtentCeiling(rows []packEntry, live map[[32]byte]bool, block int64) (dead, aligned int64) {
	var lo, hi int64
	flush := func() {
		if hi > lo {
			aligned += max(int64(0), hi/block*block-(lo+block-1)/block*block)
		}
		lo, hi = 0, 0
	}
	for _, e := range rows {
		if live[e.sha] {
			flush()
			continue
		}
		start, end := int64(e.off)-e.recHdr(), int64(e.off)+int64(e.stored)
		dead += end - start
		if hi != start {
			flush()
		}
		if hi == 0 {
			lo = start
		}
		hi = end
	}
	flush()
	return
}

func TestLR804DeadExtentCeiling(t *testing.T) {
	var rows []packEntry
	start := int64(16)
	live := map[[32]byte]bool{}
	for i, n := range []int64{8000, 4500, 700, 4096, 200} {
		e := packEntry{v2: true}
		e.sha[0] = byte(i)
		e.off = uint64(start + e.recHdr())
		e.stored = uint32(n - e.recHdr())
		rows = append(rows, e)
		start += n
		if i == 2 {
			live[e.sha] = true
		}
	}
	d, a := lr804DeadExtentCeiling(rows, live, 4096)
	if d != 16796 || a != 8192 {
		t.Fatal("extent rounding or disabled interval", d, a)
	}
}

func TestLR804ActualFinalPackLayouts(t *testing.T) {
	dir := os.Getenv("LR804_ROOT")
	if dir == "" {
		t.Skip("set LR804_ROOT")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "lr804", "tmp", "layout.json"))
	if e != nil {
		t.Fatal(e)
	}
	var plans []lr804Plan
	if e = json.Unmarshal(raw, &plans); e != nil || len(plans) != 6 {
		t.Fatal(e, len(plans))
	}
	for i := 0; i < len(plans); i += 2 {
		a, b := plans[i], plans[i+1]
		if a.Family != b.Family || a.Mode != b.Mode || a.Policy != "fifo" || b.Policy != "fixed" {
			t.Fatal("bad comparison")
		}
		t.Run(a.Family+"-"+a.Mode, func(t *testing.T) {
			payload := make(map[[32]byte][]byte)
			for _, p := range []lr804Plan{a, b} {
				for _, pack := range p.Packs {
					for _, id := range pack {
						k, e := decodeHexSHA256(id)
						if e != nil {
							t.Fatal(e)
						}
						payload[k] = nil
					}
				}
			}
			roots := lr804Input(t, dir, a.Family, a.Mode, payload)
			for k, v := range payload {
				if len(v) == 0 {
					t.Fatalf("missing native bytes %x", k)
				}
			}
			for _, p := range []lr804Plan{a, b} {
				t.Run(p.Policy, func(t *testing.T) {
					d := t.TempDir()
					s, e := OpenStore(d)
					if e != nil {
						t.Fatal(e)
					}
					t.Cleanup(func() { s.Close() })
					c := newPackCompressor()
					var size, alloc, dead, aligned int64
					var fs syscall.Statfs_t
					if e := syscall.Statfs(d, &fs); e != nil || fs.Bsize <= 0 {
						t.Fatal("filesystem geometry", e, fs.Bsize)
					}
					live := map[[32]byte]bool{}
					for _, ix := range p.Versions {
						for _, x := range roots[ix] {
							for _, d := range x.refs {
								live[d] = true
							}
						}
					}
					for _, ids := range p.Packs {
						b, e := s.newPackBuilder(tierHot, c, len(ids))
						if e != nil {
							t.Fatal(e)
						}
						for _, id := range ids {
							k, e := decodeHexSHA256(id)
							if e != nil {
								b.Abort()
								t.Fatal(e)
							}
							b.Add(k, payload[k])
						}
						path, rows, e := b.Finish()
						if e != nil {
							t.Fatal(e)
						}
						st, e := os.Stat(path)
						if e != nil {
							t.Fatal(e)
						}
						bstat, ok := st.Sys().(*syscall.Stat_t)
						if !ok {
							t.Fatal("no block accounting")
						}
						if st.Size() > 4<<20 {
							t.Fatal("pack exceeded priced target", st.Size())
						}
						size += st.Size()
						alloc += bstat.Blocks * 512
						z, trimGuess := lr804DeadExtentCeiling(rows, live, fs.Bsize)
						dead += z
						aligned += trimGuess
						if _, e = s.publishPackExact(tierHot, path, rows, &b.sum); e != nil {
							t.Fatal(e)
						}
					}
					if size != p.Expected {
						t.Fatal("measured size differs", size, p.Expected)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					reopened, e := OpenStore(d)
					if e != nil {
						t.Fatal(e)
					}
					defer reopened.Close()
					handles := &packHandles{}
					defer handles.close()
					count, touches := 0, 0
					for _, ix := range p.Versions {
						seen := map[int32]bool{}
						for _, x := range roots[ix] {
							h := sha256.New()
							var n int
							for _, d := range x.refs {
								loc, ok := reopened.packLookup(d)
								if !ok {
									t.Fatal("retained digest missing", ix)
								}
								seen[loc.pack] = true
								got, e := reopened.casReadH(d, nil, handles)
								if e != nil {
									t.Fatal(e)
								}
								n += len(got)
								h.Write(got)
							}
							if n != x.n || [32]byte(h.Sum(nil)) != x.want {
								t.Fatal("retained root bytes differ", ix, count)
							}
							count++
						}
						touches += len(seen)
					}
					if touches != p.PackTouches {
						t.Fatal("physical locator root touches differ", touches, p.PackTouches)
					}
					if aligned > dead || aligned > alloc {
						t.Fatal("extent ceiling does not fit", aligned, dead, alloc)
					}
					t.Logf("LR804 %s/%s %s file_bytes=%d alloc_bytes=%d packs=%d root_touches=%d exact_objects=%d modeled_rewrites=%d block_bytes=%d dead_body_bytes=%d fully_dead_blocks_bytes=%d", a.Family, a.Mode, p.Policy, size, alloc, len(p.Packs), touches, count, p.Rewrites, fs.Bsize, dead, aligned)
				})
			}
		})
	}
}
