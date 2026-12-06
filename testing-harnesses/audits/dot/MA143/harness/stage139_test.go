package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type stagedFixture139 struct {
	n     int
	shape string
	asset []byte
}

func (f stagedFixture139) row(i int) []byte {
	b := make([]byte, f.n)
	if len(f.asset) > 0 {
		start := (i*72031 + i*i*59) % (len(f.asset) - len(b) + 1)
		copy(b, f.asset[start:])
	} else if f.shape == "mix" && i%2 != 0 {
		x := uint64(i*1317 + 9137)
		for j := 0; j+8 <= len(b); j += 8 {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			binary.LittleEndian.PutUint64(b[j:j+8], x)
		}
	} else {
		for j := range b {
			b[j] = byte(((j >> 2) + i*11) % 127)
		}
	}
	binary.LittleEndian.PutUint32(b, uint32(i))
	return b
}
func (f stagedFixture139) batch(n int) ([]compactCandidate, map[[32]byte]int) {
	b := make([]compactCandidate, n)
	m := make(map[[32]byte]int, n)
	for i := range b {
		d := sha256.Sum256(f.row(i))
		b[i].sum = d
		b[i].size = int64(f.n)
		m[d] = i
	}
	return b, m
}
func open139(t *testing.T) *packBuilder {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "stage139")
	if e != nil {
		t.Fatal(e)
	}
	b := &packBuilder{f: f, path: f.Name(), w: newPackWriter(f), off: packHeaderSize}
	t.Cleanup(b.Abort)
	var h [packHeaderSize]byte
	putPackHeader(h[:])
	b.w.Write(h[:])
	return b
}

func TestMA139Evidence(t *testing.T) {
	mode := os.Getenv("ZS_MA139_SHAPE")
	if mode == "" {
		t.Skip("choose compressed,raw,mix,small,authentic")
	}
	f := stagedFixture139{n: 64 << 10, shape: mode}
	n := 195
	if mode == "small" {
		f.n = 256
		n = 1537
	}
	if mode == "authentic" {
		b, e := os.ReadFile(os.Getenv("ZS_MA139_ASSET"))
		if e != nil || len(b) < f.n {
			t.Fatal("authentic source", len(b), e)
		}
		f.asset = b
	}
	batch, ids := f.batch(n)
	b := open139(t)
	var comp *packCompressor
	if mode != "raw" && mode != "small" {
		comp = newPackCompressor()
	}
	read := func(sum [32]byte) ([]byte, error) {
		i, ok := ids[sum]
		if !ok {
			return nil, fmt.Errorf("wrong digest")
		}
		d := f.row(i)
		if sha256.Sum256(d) != sum {
			return nil, fmt.Errorf("wrong bytes")
		}
		return d, nil
	}
	func() { runtime.GC(); runtime.GC() }()
	var before, after, first runtime.MemStats
	runtime.ReadMemStats(&before)
	var measured bool
	charge := int64(0)
	pause := func(n int64) error {
		charge += n
		if !measured && os.Getenv("ZS_MA139_HEAP") == "1" {
			runtime.GC()
			runtime.ReadMemStats(&first)
			measured = true
		}
		return nil
	}
	start := time.Now()
	var s Store
	err := s.stageRecordsParallel(b, batch, read, func(_ compactCandidate, e error) error { return e }, comp, 2, pause)
	if err != nil {
		t.Fatal(err)
	}
	path, rows, err := b.Finish()
	dur := time.Since(start)
	if err != nil || len(rows) != n || charge != int64(n*f.n) {
		t.Fatal("finish", len(rows), charge, err)
	}
	runtime.ReadMemStats(&after)
	raw := 0
	ordinal := 0
	info, _, e := verifyPackFileWhile(path, func(row packEntry, data, stored []byte) bool {
		if ordinal >= n || row.sha != batch[ordinal].sum || sha256.Sum256(data) != row.sha || len(stored) != int(row.stored) {
			t.Fatal("record mismatch", ordinal)
		}
		if row.codec == packCodecRaw {
			raw++
		}
		ordinal++
		return true
	})
	if e != nil || ordinal != n {
		t.Fatal("exact verification", e, ordinal)
	}
	var heap int64
	if measured {
		heap = int64(first.HeapAlloc) - int64(before.HeapAlloc)
	}
	fmt.Printf("EVIDENCE139\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%s\n",
		mode, os.Getenv("ZS_MA139_HEAP"), n, f.n, raw, charge, dur.Microseconds(), heap, after.TotalAlloc-before.TotalAlloc, info.id, hex.EncodeToString(b.sum[:]))
}

func TestMA139Cancel(t *testing.T) {
	sentinel := errors.New("MA139 deterministic local cancellation")
	spec := stagedFixture139{n: 2048, shape: "compress"}
	const n = 195
	batch, ids := spec.batch(n)
	for _, shape := range []string{"pause", "abort", "skip", "budget", "ok"} {
		t.Run(shape, func(t *testing.T) {
			b := open139(t)
			if shape == "budget" {
				b.limitBytes = packFixedBytes + 1
			}
			const failure = 0
			var reads atomic.Int64
			read := func(sha [32]byte) ([]byte, error) {
				reads.Add(1)
				i := ids[sha]
				out := spec.row(i)
				if (shape == "skip" || shape == "abort") && i == failure {
					return out[:7], sentinel
				}
				return out, nil
			}
			var charge int64
			pause := func(n int64) error {
				charge += n
				if shape == "pause" {
					return sentinel
				}
				return nil
			}
			skip := func(_ compactCandidate, e error) error {
				if shape == "abort" {
					return e
				}
				return nil
			}
			var s Store
			err := s.stageRecordsParallel(b, batch, read, skip, newPackCompressor(), 3, pause)
			switch shape {
			case "pause":
				if !errors.Is(err, sentinel) || reads.Load() != 64 || charge != 64*2048 || b.Records() != 0 {
					t.Fatal("pause escaped or appended", err, reads.Load(), charge, b.Records())
				}
			case "abort":
				if !errors.Is(err, sentinel) || reads.Load() != 128 || charge != 63*2048+7 || b.Records() != 0 {
					t.Fatal("skip refusal did not drain prepared window", err, reads.Load(), charge, b.Records())
				}
			case "budget":
				if !errors.Is(err, errMaintStageBudget) || reads.Load() != 128 || charge != 64*2048 || b.Records() != 0 {
					t.Fatal("budget did not drain prepared window", err, reads.Load(), charge, b.Records())
				}
			case "skip", "ok":
				want, wantCharge := n, int64(n*2048)
				if shape == "skip" {
					want--
					wantCharge -= 2048 - 7
				}
				if err != nil || reads.Load() != n || charge != wantCharge || b.Records() != want {
					t.Fatal("wrong append", err, reads.Load(), charge, b.Records())
				}
				if shape == "skip" && b.entries[0].sha != batch[1].sum {
					t.Fatal("skip did not preserve order")
				}
			}
		})
	}
}
