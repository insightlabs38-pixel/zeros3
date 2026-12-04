package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

type lr9Fixture struct {
	name    string
	batch   []compactCandidate
	payload map[[32]byte][]byte
}

func (f *lr9Fixture) add(p []byte) {
	h := sha256.Sum256(p)
	if _, ok := f.payload[h]; ok {
		return
	}
	f.batch = append(f.batch, compactCandidate{sum: h, size: int64(len(p))})
	f.payload[h] = bytes.Clone(p)
}

func lr9Load(t *testing.T, name string) lr9Fixture {
	t.Helper()
	f := lr9Fixture{name: name, payload: make(map[[32]byte][]byte)}
	if name == "late-skew" || name == "size-blind" || name == "tiny" {
		for i := range 384 {
			n := 2048
			if i%64 >= 61 && name == "late-skew" {
				n = 224 << 10
			}
			if name == "size-blind" {
				n = 48 << 10
			}
			p := make([]byte, n)
			if name == "late-skew" && i%64 >= 61 || name == "size-blind" && i%64 >= 61 {
				rng := rand.New(rand.NewPCG(uint64(i), 97))
				for j := range p {
					p[j] = byte(rng.Uint32() & 15)
				}
			} else {
				for j := range p {
					p[j] = byte("sample current data fields 71\n"[j%30])
				}
			}
			copy(p, strconv.Itoa(i)+" ")
			f.add(p)
		}
		return f
	}
	file, err := os.Open(filepath.Join("input", name+".tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	for total := int64(0); total < 12<<20 || len(f.batch) < 384; {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag != tar.TypeReg || hdr.Size < 384 || hdr.Size > 2<<20 {
			continue
		}
		reader := newCDCChunker(tr)
		for {
			p, err := reader.nextView()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			f.add(p)
		}
		reader.release()
		total += hdr.Size
	}
	if len(f.batch) < 384 {
		t.Fatal("not enough native chunks", name, len(f.batch))
	}
	return f
}
func lr9Store(t *testing.T) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func lr9Metrics(v []time.Duration) time.Duration {
	if len(v) == 0 {
		return 0
	}
	slices.Sort(v)
	return v[(len(v)*95+99)/100-1]
}

func TestLR9Order(t *testing.T) {
	f := lr9Load(t, "late-skew")
	for n := 1; n <= stageWindowRecords; n++ {
		for mode := 1; mode <= 3; mode++ {
			var order [stageWindowRecords]uint8
			if !lr9Order(f.batch[64-n:64], 4, mode, &order) {
				continue
			}
			seen := uint64(0)
			for i, k := range order[:n] {
				if int(k) >= n || seen>>k&1 != 0 {
					t.Fatalf("not permutation mode %d: %v", mode, order[:n])
				}
				seen |= 1 << k
				if mode == 3 && i/16 != int(k)/16 {
					t.Fatal("cohort crossed")
				}
			}
			if mode == 2 && n > 8 && f.batch[64-n+int(order[0])].size != 224<<10 {
				t.Fatal("heavy job not dispatched first")
			}
		}
	}
}
func TestLR9Failures(t *testing.T) {
	f := lr9Load(t, "late-skew")
	src := f.batch[:130]
	s := lr9Store(t)
	t.Setenv("ZEROS3_MAINT_WORKERS", "4")
	stop := errors.New("checkpoint stop")
	miss := errors.New("fixture read unavailable")
	for mode := 0; mode <= 3; mode++ {
		lr9Mode = mode
		for pass := 0; pass < 2; pass++ {
			var seen [][32]byte
			read := func(h [32]byte) ([]byte, error) {
				if h == src[4].sum || h == src[61].sum {
					return nil, miss
				}
				return f.payload[h], nil
			}
			skip := func(c compactCandidate, e error) error { seen = append(seen, c.sum); return e }
			checkpoint := func() error {
				if pass == 1 {
					return stop
				}
				return nil
			}
			path, _, err := s.stagePackWithin(tierHot, src, read, skip, newCompressor(true), -1, checkpoint, nil)
			if path != "" {
				t.Fatal("published on cancellation", path)
			}
			if pass == 0 && (!errors.Is(err, miss) || len(seen) != 1 || seen[0] != src[4].sum) {
				t.Fatal("record precedence", mode, err, len(seen))
			}
			if pass == 1 && (!errors.Is(err, stop) || len(seen) != 0) {
				t.Fatal("cancellation precedence", mode, err, len(seen))
			}
		}
	}
	lr9Mode = 0
}
func TestLR9Study(t *testing.T) {
	workers := os.Getenv("LR9_WORKERS")
	if workers == "" {
		workers = "4"
	}
	t.Setenv("ZEROS3_MAINT_WORKERS", workers)
	names := []string{"dev-2", "go-1", "kube-1", "python-1", "late-skew", "size-blind", "tiny"}
	if os.Getenv("LR9_SCREEN") == "1" {
		names = []string{"dev-2", "late-skew", "tiny"}
	}
	reps := 5
	if v, err := strconv.Atoi(os.Getenv("LR9_REPS")); err == nil && v > 0 {
		reps = v
	}
	s := lr9Store(t)
	defer func() { lr9Mode = 0; lr9Observe = nil }()
	for _, name := range names {
		f := lr9Load(t, name)
		for _, medium := range []string{"memory", "file"} {
			if medium == "file" && (name == "tiny" || name == "size-blind" || name == "late-skew") {
				continue
			}
			read := func(h [32]byte) ([]byte, error) { return bytes.Clone(f.payload[h]), nil }
			if medium == "file" {
				source, e := os.CreateTemp(t.TempDir(), "source")
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { source.Close() })
				off := make(map[[32]byte]int64, len(f.batch))
				var cursor int64
				for _, c := range f.batch {
					p := f.payload[c.sum]
					off[c.sum] = cursor
					n, e := source.Write(p)
					if e != nil || n != len(p) {
						t.Fatal("source write", e, n)
					}
					cursor += int64(n)
				}
				read = func(h [32]byte) ([]byte, error) {
					p := make([]byte, len(f.payload[h]))
					_, e := source.ReadAt(p, off[h])
					return p, e
				}
			}
			for _, zipped := range []bool{false, true} {
				if !zipped && medium == "memory" && name != "dev-2" && name != "tiny" && name != "late-skew" {
					continue
				}
				if !zipped && medium == "file" && name != "kube-1" {
					continue
				}
				var want [32]byte
				var wantSize int
				for rep := -1; rep < reps; rep++ {
					for m := 0; m < 4; m++ {
						mode := 0
						if rep >= 0 {
							mode = (m + rep) % 4
						}
						var prep, wait []time.Duration
						lr9Mode = mode
						lr9Observe = func(p, w time.Duration) { prep = append(prep, p); wait = append(wait, w) }
						clock := time.Now()
						path, _, e := s.stagePack(tierHot, f.batch, read, func(_ compactCandidate, e error) error { return e }, newCompressor(zipped))
						elapsed := time.Since(clock)
						if e != nil {
							t.Fatal(e)
						}
						data, e := os.ReadFile(path)
						if e != nil {
							t.Fatal(e)
						}
						sha := sha256.Sum256(data)
						if rep == -1 {
							want = sha
							wantSize = len(data)
							if _, _, e := verifyPackFile(path); e != nil {
								t.Fatal(e)
							}
						} else {
							if sha != want || len(data) != wantSize {
								t.Fatal("pack mismatch", name, medium, zipped, mode)
							}
							fmt.Printf("LR9,%s,%s,%t,%s,%d,%d,%d,%d,%d,%d,%d,%d,%x\n", name, medium, zipped, workers, rep, mode, len(f.batch), len(prep), elapsed.Nanoseconds(), lr9Metrics(prep).Nanoseconds(), lr9Metrics(wait).Nanoseconds(), len(data), sha)
						}
						if e := os.Remove(path); e != nil {
							t.Fatal(e)
						}
						if rep == -1 {
							break
						}
					}
				}
			}
		}
	}
}
