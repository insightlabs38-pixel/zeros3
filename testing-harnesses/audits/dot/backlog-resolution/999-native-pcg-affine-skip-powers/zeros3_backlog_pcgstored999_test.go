package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"testing"
)

func TestBacklogPCGStored999(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	df133OK(t, e)
	defer func() { s.Close() }()
	df133OK(t, s.CreateBucket("b"))
	ps := df133Producers(t)
	names := []string{"numpy-pcg64-bytes", "numpy-pcg64-f8", "numpy-pcg64-f4", "numpy-pcg64-uniform", "numpy-pcg64-u1", "numpy-dxsm-bytes", "go-pcg-declared"}
	goRand := rand.NewPCG(7, 19)
	goRaw := make([]byte, 1600024)
	for i := 0; i < len(goRaw); i += 8 {
		binary.LittleEndian.PutUint64(goRaw[i:], goRand.Uint64())
	}
	goSum := sha256.Sum256(goRaw)
	ps["go-pcg-declared"] = df133Producer{Size: int64(len(goRaw)), SHA256: hex.EncodeToString(goSum[:]), Source: SourceSpec{Segments: []SourceSegment{{Bytes: int64(len(goRaw)), Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{"0x00000000000000070000000000000013"}}}}}}
	expected := map[string][]byte{}
	for _, name := range names {
		p, ok := ps[name]
		if !ok {
			t.Fatal("missing real producer", name)
		}
		_, _, all := df133Memory(t, &p.Source)
		sum := df133SHA(t, p.SHA256)
		if sha256.Sum256(all) != sum {
			t.Fatal("real producer", name)
		}
		expected[name] = all
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(all), true, ingestOptions{size: int64(len(all)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", name, ing, "application/octet-stream", nil, putCondition{})
		}
		if e != nil {
			done()
			t.Fatal(e)
		}
		out, e := s.declareSource(t.Context(), &p.Source, sum, true)
		done()
		if e != nil || !out.source {
			t.Fatal("native adopted representation", name, out, e)
		}
	}
	check := func() {
		for _, name := range names {
			all := expected[name]
			sum := sha256.Sum256(all)
			rec, e := s.authLoad(sum)
			if e != nil || rec == nil || rec.Root == nil {
				t.Fatal("native source record", name, e)
			}
			ent, m, e := s.headServed("b", name)
			if e != nil {
				t.Fatal(e)
			}
			for _, off := range []int64{0, 1, 7, 17, 524159, 524161, 1048321, int64(len(all)) - 4101} {
				if off < 0 || off+4101 > int64(len(all)) {
					continue
				}
				got, e := s.readServedRange(m, off, off+4101)
				if e != nil || !bytes.Equal(got, all[off:off+4101]) {
					t.Fatal("native served range", name, off, e)
				}
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || !bytes.Equal(got, all) {
				t.Fatal("native served whole", name, e)
			}
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("deep proof", e, vr.Issues)
		}
	}
	check()
	df133OK(t, s.Close())
	s, e = OpenStore(dir)
	df133OK(t, e)
	check()
}
