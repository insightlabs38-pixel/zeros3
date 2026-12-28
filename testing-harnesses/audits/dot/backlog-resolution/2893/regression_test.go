package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"testing"
	"time"
)

type bgzfMemo2893 struct {
	has           bool
	at            int64
	hash          [32]byte
	data          []byte
	hits, decodes int
}

func readBGZFReuse2893(b *BGZFFileReader, p []byte, off int64, m *bgzfMemo2893) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return 0, fmt.Errorf("closed")
	}
	if off < 0 {
		return 0, fmt.Errorf("negative")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off >= b.size {
		return 0, io.EOF
	}
	i := sort.Search(len(b.blocks), func(i int) bool { x := b.blocks[i]; return x.plain+int64(x.decoded) > off })
	raw := make([]byte, bgzfBlockMax)
	n := 0
	for ; i < len(b.blocks) && n < len(p); i++ {
		x := b.blocks[i]
		if x.decoded == 0 {
			continue
		}
		if e := bgzfReadExact(b.src, raw[:x.compressed], x.off); e != nil {
			return n, e
		}
		if sha256.Sum256(raw[:x.compressed]) != x.sum {
			return n, errRepMismatch
		}
		var plain []byte
		if m.has && m.at == x.off && m.hash == x.sum {
			plain = m.data
			m.hits++
		} else {
			pp, e := bgzfDecodeBlock(raw[:x.compressed])
			if e != nil {
				return n, e
			}
			plain = pp
			m.decodes++
			if len(plain) != int(x.decoded) {
				return n, errRepMismatch
			}
			m.has, m.at, m.hash, m.data = true, x.off, x.sum, plain
		}
		if len(plain) != int(x.decoded) {
			return n, errRepMismatch
		}
		skip := max(off+int64(n)-x.plain, 0)
		n += copy(p[n:], plain[skip:])
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func TestBacklogBGZFFreshVerifiedPlainMemo2893(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam")
	must(e)
	gz, e := gzip.NewReader(bytes.NewReader(raw))
	must(e)
	oracle, e := io.ReadAll(gz)
	must(e)
	must(gz.Close())
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	f, e := w.OpenFile("/data.bam", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt(raw, 0)
	must(e)
	must(f.Close())
	root, e = w.Commit()
	must(e)
	must(w.Close())
	b, e := s.FileTreeOpenBGZF(context.Background(), root.Tree, root.Gen, "/data.bam", 0)
	must(e)
	defer b.Close()
	type q struct {
		off int64
		n   int
	}
	cases := map[string][]q{}
	rng := rand.New(rand.NewSource(2893))
	for i := 0; i < 256; i++ {
		// Dominant repeat on one actual nonempty dense block, mixed block-local
		// groups, and independent uniform requests. Same source and exact bytes.
		x := b.blocks[8]
		off := x.plain + int64(i*67)%max(1, int64(x.decoded)-4096)
		cases["repeat"] = append(cases["repeat"], q{off, 4096})
		x = b.blocks[(i/8)%max(1, len(b.blocks)-1)]
		off = x.plain + int64(i*83)%max(1, int64(x.decoded)-4096)
		cases["grouped"] = append(cases["grouped"], q{off, int(min(4096, b.Size()-off))})
		off = rng.Int63n(b.Size() - 4096)
		cases["uniform"] = append(cases["uniform"], q{off, 4096})
	}
	for _, name := range []string{"repeat", "grouped", "uniform"} {
		for rep := 0; rep < 4; rep++ {
			for j := 0; j < 2; j++ {
				mode := (rep + j) % 2
				memo := &bgzfMemo2893{}
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for _, x := range cases[name] {
					out := make([]byte, x.n)
					var n int
					var e error
					if mode == 0 {
						n, e = b.ReadAt(out, x.off)
					} else {
						n, e = readBGZFReuse2893(b, out, x.off, memo)
					}
					must(e)
					if n != len(out) || !bytes.Equal(out, oracle[x.off:x.off+int64(x.n)]) {
						t.Fatal("actual range")
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&after)
				t.Logf("actual case=%s mode=%d rep=%d wall=%s alloc=%d reuse=%d decode=%d held=%d", name, mode, rep, wall, after.TotalAlloc-before.TotalAlloc, memo.hits, memo.decodes, cap(memo.data))
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
