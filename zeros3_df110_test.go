package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// df110Planes returns n bytes shaped like the exponent plane of a float tensor: a skewed symbol distribution and
// no repeated strings (compress/flate's levels 1-6 find no match in it and store it).
func df110Planes(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 110))
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(0x80 + int(math.Round(r.NormFloat64()*10)))
	}
	return b
}

// TestDF110EntropyRecords: a record level 6 leaves raw is retried Huffman-only; the record decodes exactly with
// the ordinary DEFLATE decoder, packPriceLen prices what the writer stores, and random and text records keep the
// codec and length they had.
func TestDF110EntropyRecords(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 200<<10)
	for i := range random {
		random[i] = byte(r.Uint32())
	}
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog, again and again; "), 3000)
	bf16 := make([]byte, 0, 256<<10) // interleaved little-endian words: random mantissa byte, skewed exponent byte
	for _, e := range df110Planes(3, 128<<10) {
		bf16 = append(bf16, byte(r.Uint32()), e)
	}
	cases := []struct {
		name  string
		data  []byte
		codec byte
		max   float64 // stored/logical upper bound
	}{
		{"plane", df110Planes(1, 256<<10), packCodecDeflate, 0.75},
		{"bf16", bf16, packCodecDeflate, 0.95},
		{"small-plane", df110Planes(2, 300), packCodecDeflate, 0.9},
		{"random", random, packCodecRaw, 1},
		{"text", text, packCodecDeflate, 0.05},
	}
	for _, c := range cases {
		pc := newPackCompressor()
		out, codec := pc.encode(c.data)
		out = bytes.Clone(out)
		if codec != c.codec || float64(len(out)) > c.max*float64(len(c.data)) {
			t.Fatalf("%s: codec %d, %d of %d bytes", c.name, codec, len(out), len(c.data))
		}
		if price := packDeflateLen(c.data); price != int64(len(out)) {
			t.Fatalf("%s: priced %d, stored %d", c.name, price, len(out))
		}
		got, err := decodePackPayload(codec, out, uint32(len(c.data)), sha256.Sum256(c.data), nil)
		if err != nil || !bytes.Equal(got, c.data) {
			t.Fatalf("%s: decode: %v", c.name, err)
		}
		// the level-6 attempt alone: what the fallback replaces
		packNoEntropyRetry = true
		out6, codec6 := newPackCompressor().encode(c.data)
		price6 := packDeflateLen(c.data)
		packNoEntropyRetry = false
		if c.name == "text" && (codec6 != codec || !bytes.Equal(out6, out)) {
			t.Fatalf("text: the retry changed a level-6 record")
		}
		if c.name == "plane" && (codec6 != packCodecRaw || price6 != int64(len(c.data))) {
			t.Fatalf("plane: level 6 alone gave codec %d (%d bytes): the fixture no longer shows the stored block", codec6, len(out6))
		}
		t.Logf("%s: %d -> %d (level 6 alone: codec %d, %d)", c.name, len(c.data), len(out), codec6, len(out6))
	}
}

// df110ZN7Policy is the serving default (global optimizer).
func df110ZN7Policy(noZN7 bool) OptimizePolicy {
	p := defaultServeOptimizePolicy()
	p.Apply = true
	p.NoZN7 = noZN7
	return p
}

// TestDF110ZN7GlobalOption: the serving default offers ZN7 containers for a float model history, admits them, and
// the store reads every version exactly (whole, ranges across window and tensor boundaries, large ranges) through
// reopen, reclaim and deep verify; the feature marker fences older builds; a second pass is a no-op priced from
// the plan cache; NoZN7 keeps them out.
func TestDF110ZN7GlobalOption(t *testing.T) {
	l, vs := df110History(t)
	rep, err := l.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false))
	if err != nil || rep.Failed != 0 {
		t.Fatalf("optimize: %v failed %d", err, rep.Failed)
	}
	n := zn7Containers(t, l.s)
	if n == 0 || rep.ZN7 == nil || rep.ZN7.Options == 0 {
		t.Fatalf("no ZN7 container admitted: %d, stats %+v, changes %+v", n, rep.ZN7, rep.Changes)
	}
	t.Logf("containers %d, stats %+v", n, *rep.ZN7)
	df110Versions(t, l, vs)
	l.verifyOK("zn7 optimized")
	l.reclaim()
	l.close()
	raw, _ := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	if !strings.Contains(string(raw), `"zn7"`) {
		t.Fatalf("the store does not carry the zn7 feature: %s", raw)
	}
	l.open()
	df110Versions(t, l, vs)
	l.verifyOK("zn7 reopened")
	again, err := l.s.AuthorityOptimize(context.Background(), df110ZN7Policy(false))
	if err != nil || again.Applied != 0 || again.Failed != 0 {
		t.Fatalf("second pass: %v applied %d failed %d", err, again.Applied, again.Failed)
	}
	if zn7Containers(t, l.s) != n {
		t.Fatalf("second pass changed the containers")
	}

	l2, vs2 := df110History(t)
	if _, err := l2.s.AuthorityOptimize(context.Background(), df110ZN7Policy(true)); err != nil {
		t.Fatal(err)
	}
	if zn7Containers(t, l2.s) != 0 {
		t.Fatal("NoZN7 admitted a container")
	}
	df110Versions(t, l2, vs2)
}

// df110History stores four synthetic float checkpoints as versions of one key (a training history).
func df110History(t *testing.T) (*authLab, [][]byte) {
	l := newAuthLab(t)
	vs := zn7Versions(311, 4)
	for _, v := range vs {
		l.put("model/model.safetensors", v)
	}
	l.reclaim()
	return l, vs
}

// df110Versions reads every version of the history whole and in ranges (df110RangeSet) and compares them with
// the original bytes.
func df110Versions(t *testing.T, l *authLab, vs [][]byte) {
	t.Helper()
	old, _, err := l.s.ListVersions("b", "model/model.safetensors")
	if err != nil || len(old) < len(vs)-1 {
		t.Fatalf("versions: %v (%d)", err, len(old))
	}
	for i, want := range vs {
		var man manifestV1
		if i == len(vs)-1 {
			_, man, err = l.s.HeadObject("b", "model/model.safetensors")
		} else {
			man, err = l.s.readVerifiedManifest(old[i].manifestUUID, old[i].manifestSHA256)
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, rg := range append(df110RangeSet(want, uint64(i)), [2]int64{0, int64(len(want)) - 1}) {
			got, err := df110Read(l.s, man, rg[0], rg[1])
			if err != nil || !bytes.Equal(got, want[rg[0]:rg[1]+1]) {
				t.Fatalf("version %d range %d-%d: %v (%d bytes)", i, rg[0], rg[1], err, len(got))
			}
		}
	}
}

// df110Read reads [off, end] of a version through the store's object reader.
func df110Read(s *Store, man manifestV1, off, end int64) ([]byte, error) {
	rd := s.openObjectReader(man, byteRange{off, end})
	defer rd.close()
	out := make([]byte, 0, end-off+1)
	for {
		b, err := rd.next()
		out = append(out, b...)
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return out, err
		}
	}
}

// df110RangeSet is ranges of a model file at tensor, window and object boundaries, short and long, and random.
func df110RangeSet(want []byte, seed uint64) [][2]int64 {
	r := rand.New(rand.NewPCG(110, seed))
	size := int64(len(want))
	hdr := int64(binary.LittleEndian.Uint64(want[:8])) + 8
	var rs [][2]int64
	add := func(lo, hi int64) {
		lo, hi = max(0, lo), min(hi, size-1)
		if lo <= hi {
			rs = append(rs, [2]int64{lo, hi})
		}
	}
	for _, a := range []int64{0, 7, 8, hdr - 3, hdr, hdr + 1, hdr + 512*512*2 - 2, hdr + 512*512*2, hdr + 3*512*512*2 + 4093, size - 4096, size - 1} {
		add(a, a+4095)
		add(a, a+300<<10)
	}
	for range 24 {
		a := r.Int64N(size)
		add(a, a+1+r.Int64N(1<<20))
	}
	add(1, size-2)
	return rs
}

// df110Ranges reads df110RangeSet of every current object and compares them with the original bytes.
func df110Ranges(t *testing.T, l *authLab) {
	t.Helper()
	for key, want := range l.want {
		for _, rg := range df110RangeSet(want, 7) {
			lo, hi := rg[0], rg[1]
			_, _, got, err := l.s.GetObjectRange("b", key, byteRange{lo, hi})
			if err != nil || !bytes.Equal(got, want[lo:hi+1]) {
				t.Fatalf("%s range %d-%d: %v (%d bytes)", key, lo, hi, err, len(got))
			}
		}
	}
}

// TestAuthorityDF110ModelRanges (F32 M2/M2c): served ranges of model (kind 8) representations read only what they overlap,
// exactly at every kind of boundary, and a damaged pack never yields wrong bytes.
func TestAuthorityDF110ModelRanges(t *testing.T) {
	l := zn7Lab(t, 4)
	l.reclaim()
	p := df110ZN7Policy(false)
	p.AllowDelta = false // structural representations only: the model kind
	rep, err := l.s.AuthorityOptimize(context.Background(), p)
	if err != nil || rep.Failed != 0 {
		t.Fatalf("optimize: %v failed %d", err, rep.Failed)
	}
	if rep.Applied == 0 {
		l.migrate(AuthPolicy{MinSaving: -100, MaxDepth: 2, MaxBases: 2, AllowRep: true, NoZN7: true})
	}
	models := 0
	for _, k := range []string{"model/v0.safetensors", "model/v1.safetensors", "model/v2.safetensors", "model/v3.safetensors"} {
		sha := sha256.Sum256(l.want[k])
		if rec, _ := l.s.authLoad(sha); rec != nil && rec.Form == authFormRep {
			if kd, _, _ := l.s.repTopCodec(rec.Root); kd == repKindModel {
				models++
			}
		}
	}
	if models == 0 {
		t.Fatal("no model representation admitted")
	}
	l.reclaim()
	var stored int64
	repSourceObserver = func(st repReadStats, _ repCodecTrace) { stored += st.StoredBytes }
	defer func() { repSourceObserver = nil }()
	for key, want := range l.want {
		for _, a := range []int64{0, 4093, int64(len(want)) / 2, int64(len(want)) - 4096} {
			_, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + 4095})
			if err != nil || !bytes.Equal(got, want[a:a+4096]) {
				t.Fatalf("%s 4 KiB at %d: %v", key, a, err)
			}
		}
	}
	repSourceObserver = nil
	var whole int64 // what the same 16 reads cost as whole reconstructions
	for _, w := range l.want {
		whole += 4 * int64(len(w))
	}
	t.Logf("%d model representations; 16 ranges of 4 KiB read %d stored bytes (whole reconstructions: %d)", models, stored, whole)
	if stored*8 > whole {
		t.Fatalf("4 KiB ranges read %d stored bytes, whole reconstructions %d", stored, whole)
	}
	df110Ranges(t, l)
	l.verifyOK("model ranges")
	l.offline(func() {
		entries, _ := os.ReadDir(tierPackDir(l.dir, tierHot))
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".pack") {
				p := filepath.Join(tierPackDir(l.dir, tierHot), e.Name())
				b, _ := os.ReadFile(p)
				b[len(b)/2] ^= 0x10
				os.WriteFile(p, b, 0o644)
			}
		}
	})
	for key, want := range l.want {
		for _, a := range []int64{0, int64(len(want)) / 3, int64(len(want)) / 2} {
			if _, _, got, err := l.s.GetObjectRange("b", key, byteRange{a, a + 70000}); err == nil && !bytes.Equal(got, want[a:a+70001]) {
				t.Fatalf("%s: damaged store served wrong bytes at %d", key, a)
			}
		}
	}
}
