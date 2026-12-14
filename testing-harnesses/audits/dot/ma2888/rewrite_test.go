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

type ma2888Keep struct {
	frames     [][]byte
	full, kept int64
	scratch    int
}

func ma2888Select(groups []*agGroup, live uint32, reuse bool) (ma2888Keep, error) {
	var out ma2888Keep
	var scratch []byte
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
			es, _, _, bad := agScan(b, g.seq, agHeaderLen)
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
	return out, nil
}

func TestMA2888NativeRewriteScratch(t *testing.T) {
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
		a, e := ma2888Select(groups, live, false)
		mustOK(t, e)
		b, e := ma2888Select(groups, live, true)
		mustOK(t, e)
		if len(a.frames) != len(b.frames) || a.kept != b.kept || len(a.frames) == 0 {
			t.Fatal("survivor counts differ", live)
		}
		sum := sha256.New()
		for i := range a.frames {
			if !bytes.Equal(a.frames[i], b.frames[i]) {
				t.Fatal("native survivor changed or scratch alias", live, i)
			}
			sum.Write(a.frames[i])
		}
		t.Logf("MA2888 storage retained=%d canonical=%d reused=%d scratch=%d survivor_bytes=%d exact=%x", live, a.full, b.full, b.scratch, b.kept, sum.Sum(nil))
		for pair := range 7 {
			for order := range 2 {
				use := (pair+order)%2 == 1
				arm := "keep-file"
				if use {
					arm = "scratch"
				}
				runtime.GC()
				var u, z runtime.MemStats
				runtime.ReadMemStats(&u)
				c, w := df72CPU(), time.Now()
				x, e := ma2888Select(groups, live, use)
				mustOK(t, e)
				cpu, wall := df72CPU()-c, time.Since(w)
				runtime.ReadMemStats(&z)
				if len(x.frames) != len(a.frames) || x.kept != a.kept {
					t.Fatal("membership drifted", live)
				}
				runtime.KeepAlive(x)
				t.Logf("MA2888 lane=%d pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", live, pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-u.TotalAlloc, z.Mallocs-u.Mallocs)
			}
		}
	}
}
