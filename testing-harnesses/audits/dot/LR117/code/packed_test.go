package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type lr117Pos struct {
	offset uint64
	n      uint32
}
type lr117Pack struct {
	dir, path, idx string
	positions      map[[32]byte]lr117Pos
}

func lr117MakePack(t *testing.T, s *Store, order [][32]byte) lr117Pack {
	t.Helper()
	dir, e := os.MkdirTemp(s.root, "experiment-pack-")
	if e != nil {
		t.Fatal(e)
	}
	p := lr117Pack{dir: dir, path: filepath.Join(dir, "data"), idx: filepath.Join(dir, "index"), positions: map[[32]byte]lr117Pos{}}
	f, e := os.Create(p.path)
	if e != nil {
		t.Fatal(e)
	}
	offset := uint64(0)
	for _, key := range order {
		if _, ok := p.positions[key]; ok {
			continue
		}
		path := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(key[:]))
		b, e := readBoundedFile(path, metaPageLimit)
		if e != nil || len(b) > metaPageLimit || sha256.Sum256(b) != key {
			t.Fatal("invalid existing source page", path, e)
		}
		if _, e = f.Write(b); e != nil {
			t.Fatal(e)
		}
		p.positions[key] = lr117Pos{offset, uint32(len(b))}
		offset += uint64(len(b))
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	keys := append([][32]byte(nil), order...)
	sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
	idx := append([]byte("L117IDX1"), make([]byte, 8)...)
	binary.BigEndian.PutUint64(idx[8:16], uint64(len(p.positions)))
	for i, key := range keys {
		if i > 0 && key == keys[i-1] {
			continue
		}
		pos := p.positions[key]
		idx = append(idx, key[:]...)
		idx = binary.BigEndian.AppendUint64(idx, pos.offset)
		idx = binary.BigEndian.AppendUint32(idx, pos.n)
	}
	sum := sha256.Sum256(idx)
	idx = append(idx, sum[:]...)
	if e = writeFileDurable(filepath.Join(s.root, "tmp"), p.idx, idx); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(dir); e != nil {
		t.Fatal(e)
	}
	return p
}
func lr117Measure(t *testing.T, s *Store, shape string, raws [][]byte, order [][32]byte) {
	t.Helper()
	p := lr117MakePack(t, s, order)
	var block int64
	for _, name := range []string{p.dir, p.path, p.idx} {
		var st syscall.Stat_t
		if e := syscall.Stat(name, &st); e != nil {
			t.Fatal(e)
		}
		block += st.Blocks * 512
	}
	fmt.Printf("LR117PACK %s %d %d\n", shape, len(p.positions), block)
	loaded, e := lr117IndexLoad(p)
	if e != nil || !reflect.DeepEqual(loaded, p.positions) {
		t.Fatal("index read mismatch", e)
	}
	want, e := s.listSnapshotSummaries176()
	if e != nil {
		t.Fatal(e)
	}
	for rep := range 7 {
		for step := range 3 {
			mode := (rep + step) % 3
			runtime.GC()
			var memA, memB runtime.MemStats
			runtime.ReadMemStats(&memA)
			at := time.Now()
			var file *os.File
			var c snapshotPageCache177
			opens, reads, nbytes := 0, 0, 0
			positions := loaded
			if mode == 2 {
				var e error
				positions, e = lr117IndexLoad(p)
				if e != nil {
					t.Fatal(e)
				}
				opens++
			}
			if mode != 0 {
				var e error
				file, e = os.Open(p.path)
				if e != nil {
					t.Fatal(e)
				}
				opens++
			}
			var scratch []byte
			got := make([]snapshotSummary, 0, len(raws))
			for _, raw := range raws {
				summary, e := lr117Summary(s, raw, &c, func(key [32]byte, mem bool) ([]byte, error) {
					reads++
					if mode == 0 {
						opens++
						fp := filepath.Join(s.root, snapshotPagesDir, hex.EncodeToString(key[:]))
						var b []byte
						var e error
						if mem {
							b, e = readSnapshotOwned113(fp, metaPageLimit, &c.pageWork)
						} else {
							b, e = readBoundedFile(fp, metaPageLimit)
						}
						nbytes += len(b)
						return b, e
					}
					q, ok := positions[key]
					if !ok {
						return nil, os.ErrNotExist
					}
					var b []byte
					if mem {
						if cap(scratch) < int(q.n) {
							scratch = make([]byte, q.n)
						}
						b = scratch[:q.n]
					} else {
						b = make([]byte, q.n)
					}
					n, e := file.ReadAt(b, int64(q.offset))
					nbytes += n
					if n < len(b) && e == nil {
						e = io.ErrUnexpectedEOF
					}
					return b, e
				})
				if e != nil {
					t.Fatal(e)
				}
				got = append(got, summary)
			}
			if file != nil {
				file.Close()
			}
			elapsed := time.Since(at).Nanoseconds()
			runtime.ReadMemStats(&memB)
			if !reflect.DeepEqual(want, got) {
				t.Fatal("different list summaries", mode)
			}
			fmt.Printf("LR117READ %s %d %d %d %d %d %d %d\n", shape, rep, mode, opens, reads, nbytes, elapsed, memB.TotalAlloc-memA.TotalAlloc)
		}
	}
}
