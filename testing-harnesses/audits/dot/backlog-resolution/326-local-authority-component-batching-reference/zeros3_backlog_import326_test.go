package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type x326item struct {
	body  []byte
	rec   *authRecord
	parts [][]byte
}

func x326Item(t *testing.T, b []byte) x326item {
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	var pieces []authPiece
	var parts [][]byte
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		parts = append(parts, bytes.Clone(p))
		pieces = append(pieces, authPiece{sha256.Sum256(p), int64(len(p))})
	}
	return x326item{b, &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: pieces}, parts}
}
func x326CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func x326panel(t *testing.T, base, label string, items []x326item, width int) {
	t.Helper()
	dir, e := os.MkdirTemp(base, "authority-components326-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if !s.segmentsEnabled() {
		t.Fatal("native segment writer unavailable")
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var stageWall, stageCPU, pubWall, pubCPU time.Duration
	var batches, members, records, rootBatches int64
	for start := 0; start < len(items); start += width {
		stop := min(start+width, len(items))
		done := s.beginOp()
		sink := s.newComponentSink()
		oldB, oldM, oldR := s.segs.nBatches.Load(), s.segs.nMembers.Load(), s.segs.nRecords.Load()
		at, cpu := time.Now(), x326CPU()
		for _, item := range items[start:stop] {
			for i, p := range item.parts {
				if sha256.Sum256(p) != item.rec.Pieces[i].SHA {
					t.Fatal("exact component")
				}
				if e = sink.add(item.rec.Pieces[i].SHA, p); e != nil {
					t.Fatal(e)
				}
			}
		}
		if e = sink.Flush(); e != nil {
			t.Fatal(e)
		}
		sink.Abort()
		stageWall += time.Since(at)
		stageCPU += x326CPU() - cpu
		batches += s.segs.nBatches.Load() - oldB
		members += s.segs.nMembers.Load() - oldM
		records += s.segs.nRecords.Load() - oldR
		oldB = s.segs.nBatches.Load()
		at, cpu = time.Now(), x326CPU()
		// All native components of the group are committed before any record or root
		// publication. The existing per-record and per-root ordering is unchanged.
		for i, item := range items[start:stop] {
			var out bytes.Buffer
			if _, _, e = s.authProveWithOutput(t.Context(), item.rec, nil, 0, &out); e != nil || !bytes.Equal(out.Bytes(), item.body) {
				t.Fatal("durable native proof", e)
			}
			if e = s.authPublish(item.rec); e != nil {
				t.Fatal("native authority record", e)
			}
			if _, e = seal199Put(s, "b", fmt.Sprintf("v/%03d", start+i), item.body, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
		}
		pubWall += time.Since(at)
		pubCPU += x326CPU() - cpu
		rootBatches += s.segs.nBatches.Load() - oldB
		done()
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	var bytesDisk int64
	e = filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		bytesDisk += i.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i, item := range items {
		r, e := s.authLoad(item.rec.SHA)
		if e != nil || r == nil {
			t.Fatal("reopened record", e)
		}
		ent, m, e := s.headServed("b", fmt.Sprintf("v/%03d", i))
		if e != nil || ent.size != int64(len(item.body)) {
			t.Fatal("reopened root", e)
		}
		b, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(b, item.body) {
			t.Fatal("exact reopened native", e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	t.Logf("mount=%s items=%d width=%d stage_batches=%d stage_members=%d stage_records=%d root_batches=%d stage_wall=%s stage_cpu=%s publish_wall=%s publish_cpu=%s allocated=%d", label, len(items), width, batches, members, records, rootBatches, stageWall, stageCPU, pubWall, pubCPU, bytesDisk)
}
func TestBacklogImport326(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []struct {
		base, label string
		unit, n     int
	}{{root, "workspace-ext4", 4096, 64}, {os.TempDir(), "tmpfs-64k", 65536, 64}} {
		t.Run(p.label, func(t *testing.T) {
			var items []x326item
			seen := map[[32]byte]bool{}
			for i := 0; len(items) < p.n; i++ {
				o := (i * 7919) % (len(raw) - p.unit)
				item := x326Item(t, raw[o:o+p.unit])
				if !seen[item.rec.SHA] {
					seen[item.rec.SHA] = true
					items = append(items, item)
				}
			}
			for _, widths := range [][]int{{1, 8, 32}, {32, 1, 8}, {8, 32, 1}} {
				for _, w := range widths {
					x326panel(t, p.base, p.label, items, w)
				}
			}
		})
	}
}
