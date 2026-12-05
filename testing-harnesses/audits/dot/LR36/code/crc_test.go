package main

import (
	"bufio"
	"hash/crc32"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestLR36CRCComposition(t *testing.T) {
	rng := rand.New(rand.NewSource(360))
	b := make([]byte, 3<<20)
	rng.Read(b)
	sizes := []int{0, 1, 2, 4, 17, 31, 63, 65, 4095, 4096, 4097, 32767, 32768, 32769, 196607, 262144, 524288, 1 << 20, 3 << 20}
	cases := 0
	for _, n := range sizes {
		for _, p := range []int{0, min(1, n), n / 7, n / 2, max(0, n-1), n} {
			ref := crc32.Checksum(b[:n], castagnoliTable)
			left := crc32.Checksum(b[:p], castagnoliTable)
			right := crc32.Checksum(b[p:n], castagnoliTable)
			if got := authSimilarityCombinedCRC(left, right, int64(n-p)); got != ref {
				t.Fatalf("CRC concatenation failed len=%d split=%d got=%x expected=%x", n, p, got, ref)
			}
			cases++
		}
	}
	t.Logf("LR36CRC checked=%d longest_file=%d", cases, len(b))
}

type lr36ReadCounter struct {
	src   io.ReaderAt
	calls int64
	bytes int64
}

func (x *lr36ReadCounter) ReadAt(p []byte, off int64) (int, error) {
	n, err := x.src.ReadAt(p, off)
	x.calls++
	x.bytes += int64(n)
	return n, err
}
func TestLR36ReadSchedule(t *testing.T) {
	dir := t.TempDir()
	d, e := writeAuthSimilarityStageRun(dir, 23, ma54Posts(0, 32000))
	if e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(filepath.Join(dir, d.Name))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	base := &lr36ReadCounter{src: f}
	r, e := openAuthSimilarityRun(base, st.Size())
	if e != nil {
		t.Fatal(e)
	}
	body := int64(r.count) * int64(r.entry)
	old := bufio.NewReaderSize(io.NewSectionReader(base, r.base, body), 64<<10)
	var one [authSimilarityMaxEntry]byte
	for range r.count {
		if _, e = io.ReadFull(old, one[:r.entry]); e != nil {
			t.Fatal(e)
		}
	}
	exact := &lr36ReadCounter{src: f}
	cur, e := openAuthSimilarityRunCursor(exact, st.Size(), 23, d)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for {
		_, ok, e := cur.next()
		if e != nil {
			t.Fatal(e)
		}
		if !ok {
			break
		}
		n++
	}
	if n != int(r.count) || !cur.finished || base.bytes-exact.bytes != body {
		t.Fatalf("input read schedule got %d/%d, expected avoided %d", base.bytes, exact.bytes, body)
	}
	t.Logf("LR36IO rows=%d native_file=%d stock_bytes=%d cursor_bytes=%d stock_calls=%d cursor_calls=%d", n, st.Size(), base.bytes, exact.bytes, base.calls, exact.calls)
}

func TestLR36AbandonedFileCleanup(t *testing.T) {
	dir := t.TempDir()
	r, _ := lr36Files(t, dir, []int{16, 16, 16, 16, 16, 16, 16, 16}, false)
	// The last descriptor's full expected digest does not match the
	// ordinary closed source. Do not publish the partially emitted file.
	r.Runs[7].SHA256 = "wrong expected SHA"
	_, e := writeAuthSimilarityCursorRun(dir, r.Generation, r.Runs, 128, true)
	if e == nil {
		t.Fatal("no refusal for mismatched full descriptor")
	}
	children, e := os.ReadDir(dir)
	if e != nil || len(children) != len(r.Runs) {
		t.Fatalf("uncommitted output leaked: %v %v", children, e)
	}
	t.Log("LR36ABORT original runs retained and private output discarded")
}
