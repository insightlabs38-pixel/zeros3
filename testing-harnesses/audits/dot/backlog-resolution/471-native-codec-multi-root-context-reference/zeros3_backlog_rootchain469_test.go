package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only serialized reference for independently checksummed,
// content-addressed logical CDC blocks. No production wire format.
type root469Record struct {
	logical int
	dep     int
	payload []byte
	raw     bool
	sum     [32]byte
}

func root469Chunks(t *testing.T, b []byte) [][]byte {
	t.Helper()
	c := newCDCChunker(bytes.NewReader(b))
	defer c.release()
	var blocks [][]byte
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		for len(p) > 0 {
			n := min(len(p), 64<<10)
			blocks = append(blocks, bytes.Clone(p[:n]))
			p = p[n:]
		}
	}
	return blocks
}
func root469Tail(b []byte) []byte { return b[max(0, len(b)-(32<<10)):] }
func root469Encode(blocks [][]byte, group int, anchor bool) ([]root469Record, int64, time.Duration) {
	e := newLZRCEncoder()
	at := time.Now()
	rr := make([]root469Record, len(blocks))
	var charge int64 = 16 // reference root/group header
	for i, b := range blocks {
		d := -1
		if group > 1 && i%group != 0 {
			d = i - 1
			if anchor {
				d = i - i%group
			}
		}
		var dict []byte
		if d >= 0 {
			dict = root469Tail(blocks[d])
		}
		e.setDict(dict, nil)
		packed, ok := e.encodeBlock(nil, b, len(b)-1)
		if !ok {
			packed = b
			d = -1
		}
		rr[i] = root469Record{len(b), d, bytes.Clone(packed), !ok, sha256.Sum256(b)}
		// Full on-wire record directory: 4 logical + 4 encoded + 4 signed
		// dependency +1 encoding flag+32 content digest; 8 root offset.
		// Hash of dependency is indirect via the checked indexed predecessor.
		charge += 53 + int64(len(packed))
	}
	return rr, charge, time.Since(at)
}
func root469Wire(rr []root469Record) []byte {
	var b bytes.Buffer
	b.WriteString("R469ref1")
	binary.Write(&b, binary.LittleEndian, uint64(len(rr)))
	for _, r := range rr {
		binary.Write(&b, binary.LittleEndian, uint32(r.logical))
		binary.Write(&b, binary.LittleEndian, uint32(len(r.payload)))
		binary.Write(&b, binary.LittleEndian, int32(r.dep))
		if r.raw {
			b.WriteByte(1)
		} else {
			b.WriteByte(0)
		}
		b.Write(r.sum[:])
	}
	var off uint64
	for _, r := range rr {
		binary.Write(&b, binary.LittleEndian, off)
		off += uint64(len(r.payload))
	}
	for _, r := range rr {
		b.Write(r.payload)
	}
	return b.Bytes()
}

// Read the exact serialized reference generated above; never substitute the
// in-memory encoder records for the stored representation in verification.
func root469Parse(wire []byte, expected int) ([]root469Record, error) {
	if len(wire) < 16 || string(wire[:8]) != "R469ref1" || binary.LittleEndian.Uint64(wire[8:16]) != uint64(expected) || expected < 1 || expected > (len(wire)-16)/53 {
		return nil, fmt.Errorf("reference header")
	}
	rr := make([]root469Record, expected)
	dir := 16 + 45*expected
	payloadAt := dir + 8*expected
	var prev uint64
	for i := range rr {
		off := 16 + 45*i
		logical := binary.LittleEndian.Uint32(wire[off:])
		stored := binary.LittleEndian.Uint32(wire[off+4:])
		dep := int(int32(binary.LittleEndian.Uint32(wire[off+8:])))
		f := wire[off+12]
		pos := binary.LittleEndian.Uint64(wire[dir+8*i:])
		if logical == 0 || stored == 0 || f > 1 || dep < -1 || dep >= i || pos != prev || pos > uint64(len(wire)-payloadAt) || uint64(stored) > uint64(len(wire)-payloadAt)-pos {
			return nil, fmt.Errorf("reference directory")
		}
		rr[i] = root469Record{logical: int(logical), dep: dep, payload: wire[payloadAt+int(pos) : payloadAt+int(pos)+int(stored)], raw: f == 1}
		if rr[i].raw && (dep != -1 || logical != stored) {
			return nil, fmt.Errorf("raw record")
		}
		copy(rr[i].sum[:], wire[off+13:off+45])
		prev += uint64(stored)
	}
	if prev != uint64(len(wire)-payloadAt) {
		return nil, fmt.Errorf("reference trailing payload")
	}
	return rr, nil
}
func root469Read(rr []root469Record, i int, c map[int][]byte, reads *int, stored *int64) ([]byte, error) {
	if x, ok := c[i]; ok {
		return x, nil
	}
	if i < 0 || i >= len(rr) {
		return nil, fmt.Errorf("local reference index")
	}
	r := rr[i]
	var dict []byte
	if r.dep >= 0 {
		if r.dep >= i {
			return nil, fmt.Errorf("reference predecessor")
		}
		x, e := root469Read(rr, r.dep, c, reads, stored)
		if e != nil {
			return nil, e
		}
		dict = root469Tail(x)
	}
	var out []byte
	if r.raw {
		out = r.payload
	} else {
		win := make([]byte, len(dict)+r.logical)
		copy(win, dict)
		var m lzrcModel
		m.reset()
		if e := lzrcDecode(win, len(dict), r.payload, &m); e != nil {
			return nil, e
		}
		out = win[len(dict):]
	}
	if len(out) != r.logical || sha256.Sum256(out) != r.sum {
		return nil, fmt.Errorf("exact reference digest")
	}
	*reads++
	*stored += int64(len(r.payload)) + 53
	c[i] = out
	return out, nil
}
func root469Verify(t *testing.T, rr []root469Record, blocks [][]byte) {
	t.Helper()
	var reads int
	var stored int64
	c := make(map[int][]byte)
	for i, b := range blocks {
		x, e := root469Read(rr, i, c, &reads, &stored)
		if e != nil || !bytes.Equal(x, b) {
			t.Fatal(i, e)
		}
	}
	rng := rand.New(rand.NewSource(469))
	for _, size := range []int{4096, 65536} {
		var allRecords, maxRecords int
		var allStored int64
		at := time.Now()
		for j := 0; j < 64; j++ {
			i := rng.Intn(len(blocks))
			start := rng.Intn(len(blocks[i]))
			n := size
			c := map[int][]byte{}
			var reads int
			var stored int64
			for n > 0 && i < len(blocks) {
				x, e := root469Read(rr, i, c, &reads, &stored)
				if e != nil {
					t.Fatal(e)
				}
				take := min(n, len(x)-start)
				if !bytes.Equal(x[start:start+take], blocks[i][start:start+take]) {
					t.Fatal("range equality")
				}
				n -= take
				i++
				start = 0
			}
			allRecords += reads
			maxRecords = max(maxRecords, reads)
			allStored += stored
		}
		t.Logf("range_size=%d queries=64 records=%d max_records=%d encoded_bytes=%d wall=%s", size, allRecords, maxRecords, allStored, time.Since(at))
	}
}
func TestBacklogRootChain469(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{
		"wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt",
		"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt",
		"ingest84/corpus/real-cldr-crd-concat",
		"elf116-corpus/rg-15.1.0.elf",
		"arrays108/fixtures/ersst-sst-hold-4-180.bin",
	}
	wheels, e := filepath.Glob(filepath.Join(root, "reference51/holdout/*/*.whl"))
	if e != nil || len(wheels) == 0 {
		t.Fatal("wheel fixture", e)
	}
	paths = append(paths, wheels[0])
	for i, path := range paths {
		t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, path))
			if filepath.IsAbs(path) {
				b, e = os.ReadFile(path)
			}
			if e != nil || len(b) == 0 {
				t.Fatal(e, len(b))
			}
			// Independent central bounded windows, not claim full history.
			size := min(len(b), 2<<20)
			start := (len(b) - size) / 2
			b = b[start : start+size]
			blocks := root469Chunks(t, b)
			t.Logf("file=%s size=%d corpus_sha=%x blocks=%d", path, len(b), sha256.Sum256(b), len(blocks))
			for _, mode := range []struct {
				group  int
				anchor bool
			}{{1, false}, {2, false}, {4, false}, {8, false}, {4, true}, {8, true}} {
				rr, charge, elapsed := root469Encode(blocks, mode.group, mode.anchor)
				wire := root469Wire(rr)
				if int64(len(wire)) != charge {
					t.Fatal("serialized cost", len(wire), charge)
				}
				t.Logf("group=%d anchor=%t wire=%d wire_sha=%x encode=%s", mode.group, mode.anchor, len(wire), sha256.Sum256(wire), elapsed)
				decoded, err := root469Parse(wire, len(blocks))
				if err != nil {
					t.Fatal(err)
				}
				root469Verify(t, decoded, blocks)
			}
		})
	}
}
