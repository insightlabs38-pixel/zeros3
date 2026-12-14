package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type ma2901Keep struct {
	frames     [][]byte
	full, kept int64
	scratch    int
	rows       int
}

func ma2901Select(groups []*agGroup, live uint32, mode int) (ma2901Keep, error) {
	var out ma2901Keep
	var scratch []byte
	var typed []agEnt
	reuse := mode > 0
	keep := func(e agEnt) bool { return binary.LittleEndian.Uint32(e.sha[:4])%100 < live }
	// Repeat authentic files to price multiple victim-buffer owners; the result
	// is a selection kernel rather than a mutable-store compaction.
	for range 8 {
		for _, g := range groups {
			var b []byte
			var err error
			if reuse {
				scratch = slices.Grow(scratch[:0], int(g.end))[:int(g.end)]
				_, err = io.ReadFull(io.NewSectionReader(g.f, 0, g.end), scratch)
				b = scratch
			} else {
				b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
			}
			if err != nil {
				return out, err
			}
			var es []agEnt
			var bad []string
			if mode == 2 {
				es, _, _, bad = ma2901Scan(b, g.seq, agHeaderLen, typed)
				typed = es
			} else {
				es, _, _, bad = agScan(b, g.seq, agHeaderLen)
			}
			if len(bad) != 0 {
				return out, errAG
			}
			var own []byte
			if reuse {
				count := 0
				for _, e := range es {
					if keep(e) {
						count += int(e.loc.n)
					}
				}
				own = make([]byte, 0, count)
				out.full += int64(cap(own))
			}
			first := len(out.frames)
			for _, e := range es {
				if !keep(e) {
					continue
				}
				p := b[e.loc.off : e.loc.off+e.loc.n]
				out.kept += e.loc.n
				if reuse {
					i := len(own)
					own = append(own, p...)
					p = own[i:len(own):len(own)]
				}
				out.frames = append(out.frames, p)
			}
			if !reuse && len(out.frames) > first {
				out.full += int64(cap(b))
			}
		}
	}
	out.scratch = cap(scratch)
	out.rows = cap(typed)
	return out, nil
}

func TestMA2901NativeRewriteScratch(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	files, e := os.ReadDir(root)
	mustOK(t, e)
	var groups []*agGroup
	for _, f := range files {
		name, ok := strings.CutSuffix(f.Name(), agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(name, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, f.Name()), seq)
		mustOK(t, e)
		if g.sealed {
			groups = append(groups, g)
			defer g.f.Close()
		} else {
			mustOK(t, g.f.Close())
		}
	}
	if len(groups) < 2 {
		t.Fatal("need multiple real sealed groups", len(groups))
	}
	for _, live := range []uint32{1, 10, 40} {
		a, e := ma2901Select(groups, live, 1)
		mustOK(t, e)
		b, e := ma2901Select(groups, live, 2)
		mustOK(t, e)
		if len(a.frames) != len(b.frames) || a.kept != b.kept || len(a.frames) == 0 || a.rows != 0 || b.rows == 0 {
			t.Fatal("survivor counts differ", live)
		}
		sum := sha256.New()
		for i := range a.frames {
			if !bytes.Equal(a.frames[i], b.frames[i]) {
				t.Fatal("native survivor changed or scratch alias", live, i)
			}
			sum.Write(a.frames[i])
		}
		t.Logf("MA2901 storage retained=%d canonical=%d reused=%d scratch=%d survivor_bytes=%d exact=%x", live, a.full, b.full, b.scratch, b.kept, sum.Sum(nil))
		for pair := range 7 {
			for order := range 2 {
				mode := 1 + (pair+order)%2
				arm := []string{"", "raw", "typed"}[mode]
				runtime.GC()
				var u, z runtime.MemStats
				runtime.ReadMemStats(&u)
				c, w := df72CPU(), time.Now()
				x, e := ma2901Select(groups, live, mode)
				mustOK(t, e)
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				if len(x.frames) != len(a.frames) || x.kept != a.kept {
					t.Fatal("membership drifted", live)
				}
				runtime.KeepAlive(x)
				t.Logf("MA2901 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", live, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-u.TotalAlloc, z.Mallocs-u.Mallocs)
			}
		}
	}
}
