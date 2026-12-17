package main

// DF58 exactness of the classical CDC scanner, its resumable search, the
// streaming and owned chunkers and every ingest path against a byte-at-a-time
// oracle (workloads: zeros3_df58_bench_test.go).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"strconv"
	"testing"
	"testing/iotest"
)

// df58Oracle is the CDC v1 definition one byte at a time from the chunk start,
// with the full 64-bit state.
func df58Oracle(d []byte) int {
	var h uint64
	for i := 0; i < len(d) && i < cdcMaxChunkSize; i++ {
		h = h<<1 + gearTable[d[i]]
		if n := i + 1; n >= cdcMinChunkSize && (n < cdcTargetChunkSize && h&cdcMaskS == 0 || n >= cdcTargetChunkSize && h&cdcMaskL == 0) {
			return n
		}
	}
	return min(len(d), cdcMaxChunkSize)
}

func df58Cuts(data []byte) []int {
	var cuts []int
	for off := 0; off < len(data); {
		off += df58Oracle(data[off:])
		cuts = append(cuts, off)
	}
	return cuts
}

func df58Chunks(t testing.TB, r io.Reader) []int {
	c := newCDCChunker(r)
	defer c.release()
	var cuts []int
	off := 0
	for {
		chunk, err := c.nextView()
		if err == io.EOF {
			return cuts
		}
		if err != nil {
			t.Fatal(err)
		}
		off += len(chunk)
		cuts = append(cuts, off)
	}
}

// TestDF58ExactBoundaries: the scanner, the streaming chunker under every read
// pattern, the owned chunker and the pipelined ingest return the oracle's
// boundary sequence on every corpus, around every threshold and on
// adversarial inputs.
func TestDF58ExactBoundaries(t *testing.T) {
	corp := df58Corpus()
	inputs := map[string][]byte{}
	for name, d := range corp {
		inputs[name] = d[:3<<20]
	}
	for _, n := range []int{0, 1, cdcMinChunkSize - cdcMaskLookback, cdcMinChunkSize - 1, cdcMinChunkSize, cdcMinChunkSize + 1,
		cdcTargetChunkSize - 2, cdcTargetChunkSize - 1, cdcTargetChunkSize, cdcTargetChunkSize + 1,
		cdcMaxChunkSize - 1, cdcMaxChunkSize, cdcMaxChunkSize + 1, 2*cdcMaxChunkSize - 1, 2 * cdcMaxChunkSize, 2*cdcMaxChunkSize + 1} {
		inputs["random/"+strconv.Itoa(n)] = corp["random"][:n]
	}
	// A cut exactly at min, at target-1/target (mask switch) and at max-1:
	// search the random corpus for such windows.
	for _, want := range []int{cdcMinChunkSize, cdcTargetChunkSize - 1, cdcTargetChunkSize, cdcMaxChunkSize - 1} {
		d := corp["random"]
		for off := 0; off+cdcMaxChunkSize <= len(d); off += 997 {
			if df58Oracle(d[off:]) == want {
				inputs["at/"+strconv.Itoa(want)] = d[off : off+want+cdcMaxChunkSize/2]
				break
			}
		}
	}
	// Every byte value repeated; and runs whose state never hits the masks.
	for _, v := range []byte{0, 1, 0x80, 0xff} {
		inputs[fmt.Sprintf("run/%02x", v)] = bytes.Repeat([]byte{v}, cdcMaxChunkSize*2+3)
	}
	for name, data := range inputs {
		want := df58Cuts(data)
		for _, rs := range []struct {
			name string
			wrap func(io.Reader) io.Reader
		}{
			{"whole", func(r io.Reader) io.Reader { return r }},
			{"one", iotest.OneByteReader},
			{"half", iotest.HalfReader},
			{"dataerr", iotest.DataErrReader},
			{"4k", func(r io.Reader) io.Reader { return &df58Reader{r: r, n: 4096} }},
			{"irregular", func(r io.Reader) io.Reader { return &irregularReader{r: r} }},
		} {
			if rs.name == "one" && len(data) > 1<<20 {
				continue
			}
			if got := df58Chunks(t, rs.wrap(bytes.NewReader(data))); !equalInts(got, want) {
				t.Fatalf("%s/%s: chunker cuts differ from the oracle", name, rs.name)
			}
		}
		var got []int
		for off := 0; off < len(data); {
			off += findCDCBoundary(data[off:])
			got = append(got, off)
		}
		if !equalInts(got, want) {
			t.Fatalf("%s: findCDCBoundary differs from the oracle", name)
		}
		for _, hint := range []int{0, len(data) / 2, len(data), len(data) + 100} {
			c := newOwnedCDCChunker(&irregularReader{r: bytes.NewReader(data)}, hint)
			var views [][]byte
			for {
				v, err := c.nextView()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				views = append(views, v)
			}
			// Owned views stay intact after the whole stream was read.
			off := 0
			for i, v := range views {
				if off+len(v) != want[i] || !bytes.Equal(v, data[off:off+len(v)]) {
					t.Fatalf("%s: owned view %d (hint %d) changed or misplaced", name, i, hint)
				}
				off += len(v)
			}
			if len(views) != len(want) {
				t.Fatalf("%s: owned chunker %d chunks, want %d", name, len(views), len(want))
			}
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestDF58ResumeState: resuming cdcCut at every split point of a chunk gives
// the one-shot cut and, with no cut, the one-shot final state.
func TestDF58ResumeState(t *testing.T) {
	rng := rand.New(rand.NewPCG(58, 1))
	corp := df58Corpus()
	for trial := range 4000 {
		names := []string{"random", "source", "periodic", "zeros"}
		data := corp[names[trial%len(names)]]
		off := rng.IntN(len(data) - cdcMaxChunkSize)
		d := data[off : off+1+rng.IntN(cdcMaxChunkSize)]
		n0, i0, h0 := cdcCut(d, 0, 0)
		n, i, h := 0, 0, uint64(0)
		for at := 0; ; {
			at = min(len(d), at+1+rng.IntN(70000))
			if n, i, h = cdcCut(d[:at], i, h); n > 0 || at == len(d) {
				break
			}
		}
		if n != n0 || n == 0 && (i != i0 || h != h0) {
			t.Fatalf("trial %d: resumed (%d,%d,%x) one-shot (%d,%d,%x)", trial, n, i, h, n0, i0, h0)
		}
		if want := df58Oracle(d); n0 != want && !(n0 == 0 && want == len(d)) {
			t.Fatalf("trial %d: cut %d oracle %d", trial, n0, want)
		}
		// With no cut the state is the full 64-bit roll from min-lookback, as
		// the incumbent scan returned it.
		if n0 == 0 && len(d) >= cdcMinChunkSize {
			var roll uint64
			for _, b := range d[cdcMinChunkSize-cdcMaskLookback:] {
				roll = roll<<1 + gearTable[b]
			}
			if h0 != roll || i0 != len(d) {
				t.Fatalf("trial %d: state %x at %d, roll %x", trial, h0, i0, roll)
			}
		}
	}
}

type df58ZeroReader struct{}

func (df58ZeroReader) Read([]byte) (int, error) { return 0, nil }

type df58ErrAfter struct {
	r   io.Reader
	n   int
	err error
}

func (e *df58ErrAfter) Read(p []byte) (int, error) {
	if e.n <= 0 {
		return 0, e.err
	}
	p = p[:min(len(p), e.n)]
	n, _ := e.r.Read(p)
	e.n -= n
	if e.n <= 0 {
		return n, e.err // data together with the error
	}
	return n, nil
}

// TestDF58ReaderEdges: a source that never progresses fails instead of
// spinning, errors (with or without data) propagate, and an empty stream
// yields no chunk.
func TestDF58ReaderEdges(t *testing.T) {
	c := newCDCChunker(df58ZeroReader{})
	if _, err := c.nextView(); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("never-progressing reader: %v", err)
	}
	c.release()
	boom := errors.New("boom")
	data := df57Body(58, 2<<20)
	for _, n := range []int{0, 1, cdcMinChunkSize, 300000, 1 << 20} {
		c := newCDCChunker(&df58ErrAfter{r: bytes.NewReader(data), n: n, err: boom})
		var err error
		total := 0
		for err == nil {
			var v []byte
			v, err = c.nextView()
			total += len(v)
		}
		c.release()
		if err != boom || total > n {
			t.Fatalf("error after %d bytes: %v after %d bytes", n, err, total)
		}
	}
	for _, own := range []bool{false, true} {
		c := newCDCChunker(bytes.NewReader(nil))
		if own {
			c = newOwnedCDCChunker(bytes.NewReader(nil), 0)
		}
		if v, err := c.nextView(); err != io.EOF || v != nil {
			t.Fatalf("empty stream: %v %v", v, err)
		}
	}
}

// TestDF58IngestPaths: serial loose, segment (owned) and pipelined ingest
// produce the oracle's chunk list and object digest under fragmentation.
func TestDF58IngestPaths(t *testing.T) {
	store, _ := newBucketStore(t)
	corp := df58Corpus()
	for _, tc := range []struct {
		name string
		data []byte
		opt  ingestOptions
	}{
		{"loose", corp["source"][:3<<20], ingestOptions{}},
		{"seg", corp["random"][:300000], ingestOptions{size: 300000}},
		{"seg-short-hint", corp["random"][:300000], ingestOptions{size: 1000}},
		{"seg-long-hint", corp["periodic"][:70000], ingestOptions{size: 90000}},
		{"pipelined", corp["exe"][:8<<20], ingestOptions{size: 64 << 20}},
	} {
		for _, frag := range []int{0, 4096, 100003} {
			ing, err := store.ingestStream(&df58Reader{r: bytes.NewReader(tc.data), n: frag}, false, tc.opt)
			if tc.name == "seg-short-hint" && err != nil {
				continue // the segment sink refuses a body far beyond its declared size
			}
			if err != nil {
				t.Fatalf("%s/%d: %v", tc.name, frag, err)
			}
			want := df58Cuts(tc.data)
			off := 0
			for i, c := range ing.chunks {
				sum := sha256.Sum256(tc.data[off : off+int(c.Length)])
				off += int(c.Length)
				if i >= len(want) || off != want[i] || c.SHA256 != hex.EncodeToString(sum[:]) {
					t.Fatalf("%s/%d: chunk %d differs", tc.name, frag, i)
				}
			}
			if len(ing.chunks) != len(want) || ing.objSHA256 != sha256.Sum256(tc.data) {
				t.Fatalf("%s/%d: %d chunks want %d", tc.name, frag, len(ing.chunks), len(want))
			}
			if ing.seg != nil {
				if err := ing.seg.Flush(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

// df58Cut is the scanner entry point the shared benchmarks time.
func df58Cut(d []byte) int { return findCDCBoundary(d) }

// FuzzDF58Cut: arbitrary bytes, split anywhere, resumed search equals the
// oracle (go test -run '^$' -fuzz FuzzDF58Cut).
func FuzzDF58Cut(f *testing.F) {
	f.Add([]byte{1, 2, 3}, uint16(1), uint32(0))
	f.Fuzz(func(t *testing.T, seed []byte, split uint16, n uint32) {
		if len(seed) == 0 {
			return
		}
		// Stretch the seed past min so cuts are reachable; n picks the length.
		d := bytes.Repeat(seed, cdcMaxChunkSize/len(seed)+2)[:int(n%(cdcMaxChunkSize+2))]
		want := df58Oracle(d)
		at := min(len(d), int(split)*8)
		got, i, h := cdcCut(d[:at], 0, 0)
		if got == 0 {
			got, _, _ = cdcCut(d, i, h)
		}
		if got == 0 {
			got = len(d)
		}
		if got != want {
			t.Fatalf("len %d split %d: cut %d oracle %d", len(d), at, got, want)
		}
	})
}
