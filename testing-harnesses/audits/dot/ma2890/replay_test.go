package main

import (
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestMA2890NativeSealReplay(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	ls, e := os.ReadDir(root)
	mustOK(t, e)
	type item struct {
		path string
		seq  uint64
	}
	var files []item
	for _, f := range ls {
		stem, ok := strings.CutSuffix(f.Name(), agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		q, e := strconv.ParseUint(stem, 16, 64)
		mustOK(t, e)
		files = append(files, item{filepath.Join(root, f.Name()), q})
	}
	if len(files) < 3 {
		t.Fatal("missing default-sized groups")
	}
	reload := func(x *agLog, candidate bool) {
		x.reset()
		for _, f := range files {
			mustOK(t, ma2890OpenApply(x, f.path, f.seq, candidate))
		}
	}
	var a, b agLog
	defer a.reset()
	defer b.reset()
	reload(&a, false)
	reload(&b, true)
	if !reflect.DeepEqual(a.win, b.win) || !reflect.DeepEqual(a.wide, b.wide) || !reflect.DeepEqual(a.older, b.older) || a.last != b.last || a.decided() != 24000 {
		t.Fatal("exact deciding frame replay differs")
	}
	for i, g := range a.groups {
		other := b.groups[i]
		if other == nil || other.seq != g.seq || other.end != g.end || other.size != g.size || other.sealed != g.sealed || other.live != g.live || !reflect.DeepEqual(other.ents, g.ents) || !reflect.DeepEqual(other.damaged, g.damaged) {
			t.Fatal("exact group index differs", i)
		}
	}
	for pair := range 7 {
		for order := range 2 {
			cand := (pair+order)%2 == 1
			arm := "stock"
			if cand {
				arm = "direct"
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			c, w := df72CPU(), time.Now()
			for range 8 {
				reload(&b, cand)
				if b.decided() != 24000 {
					t.Fatal("wrong native decision count")
				}
			}
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&after)
			t.Logf("MA2890 lane=default pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d", pair, arm, cpu.Nanoseconds(), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
		}
	}
	t.Logf("MA2890 exact authority decisions=%d true-groups=%d", a.decided(), len(a.groups))
	t.Run("same-group-tomb-replacement", ma2890SameGroupTombReplacement)
}

func ma2890SameGroupTombReplacement(t *testing.T) {
	// Two normal tomb publications of the same content in one sealed group.
	const seq = 13
	sha := sha256.Sum256([]byte("same-group authority retirement repeat"))
	b := agHeader(seq)
	var ents []agEnt
	for gen := range 2 {
		tail := agTomb(sha, uint64(gen+1))
		pos := int64(len(b))
		b = append(b, tail...)
		ents = append(ents, agEnt{sha: sha, loc: agLoc{seq: seq, off: pos, n: int64(len(tail)), kind: agTombFrame}})
	}
	off := len(b)
	b = append(b, agFrame(agSealFrame, agSealPayload(ents))...)
	b = binary.LittleEndian.AppendUint64(b, uint64(off))
	b = append(b, agTrailMagic...)
	file := filepath.Join(t.TempDir(), "same-group"+agSuffix)
	mustOK(t, os.WriteFile(file, b, 0600))
	var a, z agLog
	a.reset()
	z.reset()
	defer a.reset()
	defer z.reset()
	mustOK(t, ma2890OpenApply(&a, file, seq, false))
	mustOK(t, ma2890OpenApply(&z, file, seq, true))
	if !reflect.DeepEqual(a.win, z.win) || !reflect.DeepEqual(a.older, z.older) || a.groups[seq].live != z.groups[seq].live || z.groups[seq].live != ents[1].loc.n {
		t.Fatal("same-group supersede changed live bytes or history")
	}
}
