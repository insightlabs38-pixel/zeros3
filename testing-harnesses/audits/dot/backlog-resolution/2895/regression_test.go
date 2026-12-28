package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type bgzfShortWriter2890 struct{}

func (bgzfShortWriter2890) Write(p []byte) (int, error) { return len(p) / 2, nil }
func TestBacklogNativeFileTreeBGZF2890(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	load := func(path string) ([]byte, []byte) {
		raw, e := os.ReadFile(path)
		must(e)
		z, e := gzip.NewReader(bytes.NewReader(raw))
		must(e)
		p, e := io.ReadAll(z)
		must(e)
		must(z.Close())
		return raw, p
	}
	small, sp := load("/workspace/scratch/59970b1bf780/zs-gzi2885/bgziptest.txt.gz")
	big, bp := load("/workspace/scratch/59970b1bf780/zs-bgzf2879/ce-large-seq.bam")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	write := func(gen uint64, files map[string][]byte) *FileTreeRoot {
		w, e := s.FileTreeOpen(root.Tree, gen)
		must(e)
		defer w.Close()
		for name, data := range files {
			f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
			must(e)
			n, e := f.WriteAt(data, 0)
			must(e)
			if n != len(data) {
				t.Fatal(n)
			}
			must(f.Close())
		}
		r, e := w.Commit()
		must(e)
		return r
	}
	first := write(root.Gen, map[string][]byte{"/small.bgz": small, "/big.bam": big})
	ctx := context.Background()
	a, e := s.FileTreeOpenBGZF(ctx, first.Tree, first.Gen, "/small.bgz", 0)
	must(e)
	defer a.Close()
	b, e := s.FileTreeOpenBGZF(ctx, first.Tree, first.Gen, "/big.bam", 0)
	must(e)
	defer b.Close()
	if a.Size() != int64(len(sp)) || b.Size() != int64(len(bp)) || a.CompressedSHA256() != sha256.Sum256(small) || b.CompressedSHA256() != sha256.Sum256(big) {
		t.Fatal("immutable source identity")
	}
	var idx bytes.Buffer
	must(a.WriteGZI(&idx))
	oracle, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-gzi2885/bgziptest.txt.gz.gzi")
	must(e)
	if !bytes.Equal(idx.Bytes(), oracle) {
		t.Fatal("actual external GZI")
	}
	if e = a.WriteGZI(bgzfShortWriter2890{}); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal("GZI short writer", e)
	}
	idx.Reset()
	must(b.WriteGZI(&idx))
	if len(idx.Bytes()) != 456 || sha256.Sum256(idx.Bytes()) != [32]byte{0xdd, 0x97, 0xa9, 0xae, 0xdb, 0xd7, 0x90, 0xd3, 0x99, 0x72, 0x22, 0xb9, 0xfe, 0xfb, 0x21, 0x89, 0x39, 0x45, 0xca, 0x22, 0xde, 0x1c, 0xd2, 0xf8, 0x4a, 0xda, 0x9b, 0xea, 0x70, 0xb5, 0xb7, 0xab} {
		t.Fatal("independent larger GZI")
	}
	// The exact reader owns the old generation independently of the writer.
	second := write(first.Gen, map[string][]byte{"/big.bam": small})
	if e = s.FileTreeDeleteGeneration(first.Tree, first.Gen); e == nil {
		t.Fatal("old generation not pinned")
	}
	newb, e := s.FileTreeOpenBGZF(ctx, first.Tree, 0, "/big.bam", 0)
	must(e)
	defer newb.Close()
	if newb.Size() != int64(len(sp)) || newb.CompressedSHA256() != sha256.Sum256(small) {
		t.Fatal("new head identity", second.Gen)
	}
	for k, v := range []struct {
		r *BGZFFileReader
		p []byte
	}{{a, sp}, {b, bp}, {newb, sp}} {
		var q [][2]int64
		for _, x := range v.r.blocks {
			for _, o := range []int64{max(x.plain-1, 0), x.plain, min(x.plain+1, v.r.Size())} {
				q = append(q, [2]int64{o, min(v.r.Size()-o, 4096)})
			}
		}
		rng := rand.New(rand.NewSource(int64(2890 + k)))
		for i := 0; i < 80; i++ {
			o := rng.Int63n(v.r.Size() + 1)
			q = append(q, [2]int64{o, min(v.r.Size()-o, rng.Int63n(8193))})
		}
		var wg sync.WaitGroup
		for i := 0; i < 4; i++ {
			wg.Add(1)
			go func(worker int) {
				defer wg.Done()
				for j := worker; j < len(q); j += 4 {
					x := q[j]
					p := make([]byte, x[1])
					n, e := v.r.ReadAt(p, x[0])
					if e != nil || n != len(p) || !bytes.Equal(p, v.p[x[0]:x[0]+x[1]]) {
						t.Errorf("exact range %d %v %v", k, x, e)
					}
				}
			}(i)
		}
		wg.Wait()
		out := make([]byte, len(v.p))
		n, e := v.r.ReadAt(out, 0)
		must(e)
		if n != len(out) || !bytes.Equal(out, v.p) {
			t.Fatal("exact whole")
		}
		tail := make([]byte, 7)
		n, e = v.r.ReadAt(tail, v.r.Size()-1)
		if n != 1 || !errors.Is(e, io.EOF) || tail[0] != v.p[len(v.p)-1] {
			t.Fatal("short final read")
		}
		if _, e = v.r.ReadAt(tail, -1); e == nil {
			t.Fatal("negative read")
		}
		t.Logf("actual native immutable source=%d bytes=%d decoded=%d blocks=%d exact concurrent ranges=%d", k, v.r.src.Info.Size, v.r.Size(), len(v.r.blocks), len(q))
	}
	if r, e := s.FileTreeOpenBGZF(ctx, first.Tree, first.Gen, "/big.bam", 64); e == nil {
		r.Close()
		t.Fatal("explicit directory budget")
	}
	cc, cancel := context.WithCancel(ctx)
	cancel()
	if r, e := s.FileTreeOpenBGZF(cc, first.Tree, first.Gen, "/big.bam", 0); !errors.Is(e, context.Canceled) {
		if r != nil {
			r.Close()
		}
		t.Fatal("cancel", e)
	}
	must(a.Close())
	must(b.Close())
	if _, e = b.ReadAt(make([]byte, 1), 0); !errors.Is(e, fs.ErrClosed) {
		t.Fatal("closed read")
	}
	must(s.FileTreeDeleteGeneration(first.Tree, first.Gen))
	// Local malformed data is refused during construction; no output or index.
	broken := bytes.Clone(small)
	broken[len(broken)-8] ^= 1
	third := write(second.Gen, map[string][]byte{"/invalid.bgz": broken, "/trailing.bgz": append(bytes.Clone(small), 1)})
	for _, name := range []string{"/invalid.bgz", "/trailing.bgz"} {
		if r, e := s.FileTreeOpenBGZF(ctx, third.Tree, third.Gen, name, 0); e == nil {
			r.Close()
			t.Fatal("incomplete input accepted")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogNativeBGZFVirtual2892(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/workspace/scratch/59970b1bf780/zs-bai2891"
	paths, e := filepath.Glob(filepath.Join(dir, "*.bam"))
	must(e)
	if len(paths) != 6 {
		t.Fatal("six actual fixture pairs")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(name string, b []byte) {
		f, e := w.OpenFile("/"+name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal(n)
		}
		must(f.Close())
	}
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		put(filepath.Base(p), b)
	}
	small, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-gzi2885/bgziptest.txt.gz")
	must(e)
	put("no-eof.bgz", small[:len(small)-28])
	put("embedded.bgz", append(bytes.Clone(small), small...))
	put("original.bgz", small)
	root, e = w.Commit()
	must(e)
	must(w.Close())
	type pos struct {
		v    uint64
		want int64
	}
	oracle := map[string][]pos{}
	in, e := os.Open("/tmp/zs-resume/studies/2891/out/virtual-positions.tsv")
	must(e)
	defer in.Close()
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 3 {
			t.Fatal(f)
		}
		v, e := strconv.ParseUint(f[1], 10, 64)
		must(e)
		want, e := strconv.ParseInt(f[2], 10, 64)
		must(e)
		oracle[f[0]] = append(oracle[f[0]], pos{v, want})
	}
	must(sc.Err())
	for _, p := range paths {
		name := filepath.Base(p)
		r, e := s.FileTreeOpenBGZF(context.Background(), root.Tree, root.Gen, "/"+name, 0)
		must(e)
		bad, ok := 0, 0
		for _, x := range oracle[name] {
			n, e := r.DecodedOffset(x.v)
			if x.want < 0 {
				if e == nil {
					t.Fatal("original non-boundary virtual offset accepted", name, x)
				}
				bad++
				continue
			}
			must(e)
			if n != x.want {
				t.Fatal(name, x, n)
			}
			v, e := r.VirtualOffset(n)
			must(e)
			n2, e := r.DecodedOffset(v)
			must(e)
			if n2 != n {
				t.Fatal("canonical roundtrip", name, n, v, n2)
			}
			ok++
		}
		if name == "11target.bam" && bad != 1 {
			t.Fatal("actual observed invalid index coordinate not exercised")
		}
		t.Logf("paired upstream native %s distinct valid offsets=%d invalid=%d decoded=%d marker=%v", name, ok, bad, r.Size(), r.HasTerminalEOF())
		must(r.Close())
	}
	for _, x := range []struct {
		name   string
		want   int64
		marker bool
	}{{"no-eof.bgz", 15, false}, {"embedded.bgz", 30, true}, {"original.bgz", 15, true}} {
		r, e := s.FileTreeOpenBGZF(context.Background(), root.Tree, root.Gen, "/"+x.name, 0)
		must(e)
		if r.Size() != x.want || r.HasTerminalEOF() != x.marker {
			t.Fatal(x, r.Size(), r.HasTerminalEOF())
		}
		for n := int64(0); n <= r.Size(); n++ {
			v, e := r.VirtualOffset(n)
			must(e)
			got, e := r.DecodedOffset(v)
			must(e)
			if got != n {
				t.Fatal("every logical coordinate", x, n, v, got)
			}
		}
		n, e := r.DecodedOffset(uint64(r.src.Info.Size) << 16)
		must(e)
		if n != r.Size() {
			t.Fatal("physical EOF alias")
		}
		if _, e = r.DecodedOffset(1 << 16); e == nil {
			t.Fatal("non-block coordinate")
		}
		if _, e = r.DecodedOffset(65535); e == nil {
			t.Fatal("outside first decoded block")
		}
		if _, e = r.VirtualOffset(r.Size() + 1); e == nil {
			t.Fatal("outside decoded range")
		}
		if x.name == "embedded.bgz" {
			data := make([]byte, 30)
			n, e := r.ReadAt(data, 0)
			must(e)
			if n != 30 || string(data) != "122333444455555122333444455555" {
				t.Fatal("embedded empty is not EOF")
			}
		}
		must(r.Close())
	}
	b, e := s.FileTreeOpenBGZF(context.Background(), root.Tree, root.Gen, "/original.bgz", 384)
	must(e)
	if cap(b.blocks) > 6 {
		t.Fatal("retained directory charge", cap(b.blocks))
	}
	must(b.Close())
	if b, e = s.FileTreeOpenBGZF(context.Background(), root.Tree, root.Gen, "/original.bgz", 383); e == nil {
		b.Close()
		t.Fatal("too small budget")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(fmt.Sprint(v.Issues))
	}
}

type bgzfMemo2895 struct {
	has           bool
	at            int64
	hash          [32]byte
	data          []byte
	hits, decodes int
}

func readBGZFNoReuse2895(b *BGZFFileReader, p []byte, off int64, m *bgzfMemo2895) (int, error) {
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
		if false {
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
			// Original native method does not retain the decoded block.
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

func TestBacklogNativeBGZFVerifiedMemo2895(t *testing.T) {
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
	// Actual source cache is admitted only after the same block repeats.
	begin := b.blocks[8].plain
	one := make([]byte, 1)
	_, e = b.ReadAt(one, begin)
	must(e)
	if b.memo != nil {
		t.Fatal("first touch retained")
	}
	_, e = b.ReadAt(one, begin)
	must(e)
	if len(b.memo) == 0 || len(b.memo) > 65536 {
		t.Fatal("repeat admission")
	}
	_, e = b.ReadAt(one, b.blocks[9].plain)
	must(e)
	if b.memo != nil {
		t.Fatal("different member retained previous memo")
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
				memo := &bgzfMemo2895{}
				b.mu.Lock()
				b.probed = false
				b.memo = nil
				b.mu.Unlock()
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at := time.Now()
				for _, x := range cases[name] {
					out := make([]byte, x.n)
					var n int
					var e error
					if mode == 0 {
						n, e = readBGZFNoReuse2895(b, out, x.off, memo)
					} else {
						n, e = b.ReadAt(out, x.off)
					}
					must(e)
					if n != len(out) || !bytes.Equal(out, oracle[x.off:x.off+int64(x.n)]) {
						t.Fatal("actual range")
					}
				}
				wall := time.Since(at)
				runtime.ReadMemStats(&after)
				t.Logf("actual case=%s mode=%d rep=%d wall=%s alloc=%d reuse=%d decode=%d held=%d", name, mode, rep, wall, after.TotalAlloc-before.TotalAlloc, memo.hits, memo.decodes, cap(b.memo))
			}
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
