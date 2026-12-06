package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type ma180Trace struct {
	raws   [][]byte
	visits [][][32]byte
	bytes  map[[32]byte]int
}

func ma180Collect(t *testing.T, s *Store, shape string) ma180Trace {
	t.Helper()
	if e := s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	seed := sha256.Sum256([]byte("LR117 native footprint fixture"))
	if e := os.WriteFile(filepath.Join(s.root, "journal", "metadata-page-key"), seed[:], 0600); e != nil {
		t.Fatal(e)
	}
	rows := 4096
	if shape == "small" {
		rows = 128
	}
	d := ma178Descriptor(rows)
	trace := ma180Trace{bytes: map[[32]byte]int{}}
	for version := range 12 {
		if version > 0 {
			for j := range d.Entries {
				edit := false
				switch shape {
				case "small", "stable":
					edit = j == rows/2
				case "tail":
					edit = j > rows-1-rows/16
				case "spread":
					edit = j%109 == version%109
				case "rotate":
					edit = true
				}
				if edit {
					h := sha256.Sum256([]byte(fmt.Sprintf("v%d\x00%s", version, d.Entries[j].Key)))
					d.Entries[j].ManifestSHA256 = hex.EncodeToString(h[:])
					d.Entries[j].ETag = hex.EncodeToString(h[:16])
				}
			}
		}
		d.SnapshotID = fmt.Sprintf("06600000-0000-7000-8000-%012d", version+1)
		if e := s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
		if e != nil {
			t.Fatal(e)
		}
		var order [][32]byte
		if _, _, e = s.decodeStoredSnapshot(raw, func(k [32]byte) { order = append(order, k) }); e != nil {
			t.Fatal(e)
		}
		for _, k := range order {
			if _, ok := trace.bytes[k]; ok {
				continue
			}
			f := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(k[:]))
			fi, e := os.Stat(f)
			if e != nil {
				t.Fatal(e)
			}
			trace.bytes[k] = int(fi.Size())
		}
		trace.raws = append(trace.raws, raw)
		trace.visits = append(trace.visits, order)
	}
	return trace
}
func ma180Groups(trace ma180Trace, cap int, anchor bool) [][][32]byte {
	var grouped [3][][32]byte
	live := map[[32]byte]bool{}
	for _, k := range trace.visits[7] {
		live[k] = true
	}
	seen := map[[32]byte]bool{}
	for v, path := range trace.visits {
		for _, k := range path {
			if seen[k] {
				continue
			}
			seen[k] = true
			group := 0
			if v > 7 {
				group = 2
			} else if anchor && !live[k] {
				group = 1
			}
			grouped[group] = append(grouped[group], k)
		}
	}
	var out [][][32]byte
	for _, keys := range grouped {
		var part [][32]byte
		n := 0
		for _, k := range keys {
			b := trace.bytes[k]
			if n > 0 && n+b > cap {
				out = append(out, part)
				part = nil
				n = 0
			}
			part = append(part, k)
			n += b
		}
		if len(part) > 0 {
			out = append(out, part)
		}
	}
	return out
}
func ma180Proof(t *testing.T, s *Store, root string, desc [][]byte, global ...bool) (int, int, int, int, int64) {
	t.Helper()
	want := make([]snapshotSummary, 0, len(desc))
	for _, raw := range desc {
		d, _, e := s.decodeStoredSnapshot(raw, nil)
		if e != nil {
			t.Fatal(e)
		}
		want = append(want, summarizeSnapshot(d))
	}
	at := time.Now()
	open := ma180Open
	if len(global) > 0 && global[0] {
		open = ma180GlobalOpen
	}
	place, e := open(root)
	if e != nil {
		t.Fatal(e)
	}
	rd := ma180Reader{p: place}
	defer rd.close()
	var cache snapshotPageCache177
	for i, raw := range desc {
		got, e := lr117Summary(s, raw, &cache, rd.fetch)
		if e != nil || got != want[i] {
			t.Fatal("segmented proof changed", ma180ErrorLabel(place), e)
		}
	}
	return rd.opens, rd.peak, rd.reads, rd.readBytes, time.Since(at).Nanoseconds()
}
func TestMA180ActualSegmentPlacements(t *testing.T) {
	for _, shape := range []string{"small", "stable", "tail", "spread", "rotate"} {
		t.Run(shape, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			tr := ma180Collect(t, s, shape)
			loose := ma180Blocks(t, filepath.Join(s.root, snapshotPagesDir))
			for _, cap := range []int{64 << 10, 256 << 10} {
				for _, anchor := range []bool{false, true} {
					groups := ma180Groups(tr, cap, anchor)
					dir, e := os.MkdirTemp(s.root, "full-capsule-")
					if e != nil {
						t.Fatal(e)
					}
					var segs []ma180Segment
					at := time.Now()
					for i, keys := range groups {
						seg, e := ma180WriteSegment(s, dir, i, cap, keys)
						if e != nil {
							t.Fatal(e)
						}
						segs = append(segs, seg)
					}
					if e = ma180SaveManifest(s, dir, segs); e != nil {
						t.Fatal(e)
					}
					elapsed := time.Since(at).Nanoseconds()
					opens, peak, reads, readBytes, nanos := ma180Proof(t, s, dir, tr.raws)
					if peak > 8 {
						t.Fatal("descriptor cap not enforced", peak)
					}
					fmt.Printf("MA180ALL %s %d %t %d %d %d %d %d %d %d %d\n", shape, cap, anchor, len(groups), loose, ma180Blocks(t, dir), elapsed, opens, reads, readBytes, nanos)
					global := ma180GlobalCopy(t, s, dir)
					op, pk, rd, rb, ns := ma180Proof(t, s, global, tr.raws, true)
					if pk > 8 || rd != reads || rb != readBytes {
						t.Fatal("unified extent proof differs", pk, rd, rb)
					}
					fmt.Printf("MA180GLOBAL %s %d %t %d %d %d %d %d %d\n", shape, cap, anchor, 12, len(groups), ma180Blocks(t, global), op, rd, ns)

					for _, keep := range []int{1, 3, 6} {
						dst, e := os.MkdirTemp(s.root, "retained-capsule-")
						if e != nil {
							t.Fatal(e)
						}
						live := map[[32]byte]bool{}
						for _, v := range tr.visits[len(tr.visits)-keep:] {
							for _, k := range v {
								live[k] = true
							}
						}
						kept := []ma180Segment{}
						var dead int
						for i, keys := range groups {
							preserve := false
							for _, k := range keys {
								if live[k] {
									preserve = true
									break
								}
							}
							if !preserve {
								continue
							}
							kept = append(kept, segs[i])
							old, fresh := ma180Paths(dir, i), ma180Paths(dst, i)
							for _, pair := range [][2]string{{old.path, fresh.path}, {old.idx, fresh.idx}} {
								// Link already-verified, immutable segment bytes into this isolated copy only.
								if e = os.Link(pair[0], pair[1]); e != nil {
									t.Fatal(e)
								}
							}
							for _, k := range keys {
								if !live[k] {
									dead += tr.bytes[k]
								}
							}
						}
						if e = ma180SaveManifest(s, dst, kept); e != nil {
							t.Fatal(e)
						}
						opens, peak, reads, readBytes, nanos := ma180Proof(t, s, dst, tr.raws[len(tr.raws)-keep:])
						if peak > 8 {
							t.Fatal("descriptor cap not enforced", peak)
						}
						fmt.Printf("MA180LIVE %s %d %t %d %d %d %d %d %d %d %d\n", shape, cap, anchor, keep, len(kept), ma180Blocks(t, dst), dead, opens, reads, readBytes, nanos)
						survivor := ma180GlobalCopy(t, s, dst)
						op, pk, rd, rb, ns := ma180Proof(t, s, survivor, tr.raws[len(tr.raws)-keep:], true)
						if pk > 8 || rd != reads || rb != readBytes {
							t.Fatal("unified survivor proof differs", pk, rd, rb)
						}
						fmt.Printf("MA180GLOBAL %s %d %t %d %d %d %d %d %d\n", shape, cap, anchor, keep, len(kept), ma180Blocks(t, survivor), op, rd, ns)

					}
				}
			}
		})
	}
}
