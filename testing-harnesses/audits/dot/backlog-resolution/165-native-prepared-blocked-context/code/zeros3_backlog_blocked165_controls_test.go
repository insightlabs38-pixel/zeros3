package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogBlocked165Controls(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	b, e := os.ReadFile(filepath.Join(root, "base139/zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	ctx := b[:32<<10]
	d := &packDict{data: ctx, sha: sha256.Sum256(ctx), copySHA: sha256.Sum256(append([]byte(packDictCopyMagic), ctx...))}
	lookup := func(h [32]byte) (packDictValue, error) {
		if h != d.sha {
			return packDictValue{}, fmt.Errorf("unexpected dictionary")
		}
		return packDictValue{data: ctx}, nil
	}
	prior := pdSmallRecords
	defer func() { pdSmallRecords = prior }()
	r := rand.New(rand.NewPCG(42, 91))
	for _, log := range []uint8{12, 13, 14, 15} {
		for _, dict := range []*packDict{nil, d} {
			// Ordinary mixed compressible and incompressible blocks, with final partial block.
			data := make([]byte, 9*(1<<log)+113)
			copy(data, b[1<<20:(1<<20)+len(data)])
			for i := 1; i < 8; i += 2 {
				p := data[i*(1<<log) : (i+1)*(1<<log)]
				for j := range p {
					p[j] = byte(r.Uint32())
				}
			}
			var encoded [][]byte
			var codecs []byte
			for _, on := range []bool{false, true} {
				pdSmallRecords = on
				comp := newPackCompressor()
				comp.blockLog = log
				comp.blk = dict
				z, c := comp.encode(data)
				encoded = append(encoded, bytes.Clone(z))
				codecs = append(codecs, c)
				if c != packCodecBlocked {
					t.Fatal("expected native mixed blocked record")
				}
				got := make([]byte, len(data))
				if e := decodeBlockedPayload(c, z, uint32(len(data)), got, lookup, true); e != nil || !bytes.Equal(got, data) {
					t.Fatal("native block roundtrip", e)
				}
				h, e := parsePackBlocksCodec(c, z, len(z), uint32(len(data)))
				if e != nil {
					t.Fatal(e)
				}
				raw := 0
				for _, x := range h.lens {
					if x&packBlockRaw != 0 {
						raw++
					}
				}
				if raw == 0 || raw == len(h.lens) {
					t.Fatal("mixed raw/coded shape", raw)
				}
			}
			if (dict == nil || log > 13) && (!bytes.Equal(encoded[0], encoded[1]) || codecs[0] != codecs[1]) {
				t.Fatal("nonadmitted control changed bytes")
			}
		}
	}
	// Real source chunks staged via actual serial and worker-parallel pack path,
	// with each worker's independent encoder and one shared prepared context.
	known := map[[32]byte][]byte{}
	var batch []compactCandidate
	for _, path := range []string{"base139/zeros3.go", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"} {
		src, e := os.ReadFile(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off+64<<10 <= len(src) && len(batch) < 128; off += 64 << 10 {
			q := src[off : off+64<<10]
			h := sha256.Sum256(q)
			if known[h] == nil {
				known[h] = q
				batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
			}
		}
	}
	if len(batch) < 128 {
		t.Fatalf("actual staging records=%d", len(batch))
	}
	read := func(h [32]byte) ([]byte, error) {
		if q := known[h]; q != nil {
			return q, nil
		}
		return nil, fmt.Errorf("missing chunk")
	}
	pdSmallRecords = true
	var digest [32]byte
	for _, worker := range []string{"1", "2"} {
		t.Setenv("ZEROS3_MAINT_WORKERS", worker)
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		p, entries, e := s.stagePack(tierWarm, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 13))
		if e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(raw)
		if worker == "1" {
			digest = h
		} else if h != digest {
			t.Fatal("serial/parallel native pack bytes differ")
		}
		if _, _, e = verifyPackFile(p); e != nil {
			t.Fatal(e)
		}
		if e = s.ensureFeature(packBlockedFeature); e != nil {
			t.Fatal(e)
		}
		if _, e = s.publishPack(tierWarm, p, entries); e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		for i, c := range batch {
			if i%7 != 0 {
				continue
			}
			q, e := s.casRead(c.sum)
			if e != nil || !bytes.Equal(q, known[c.sum]) {
				t.Fatal("reopen exact", e)
			}
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		t.Logf("native worker=%s exact pack=%x bytes=%d", worker, h, len(raw))
	}
}
