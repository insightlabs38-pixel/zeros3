package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// df133Producer is one object of testdata/df133: what a real producer (NumPy 2.5.3, CPython 3.13, java.util.SplittableRandom,
// struct) wrote, by SHA-256, and the description that producer can give (DF133/code/oracle.py).
type df133Producer struct {
	Size   int64
	SHA256 string
	Source SourceSpec
}

func df133Producers(t testing.TB) map[string]df133Producer {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "df133", "producers.json"))
	df133OK(t, err)
	var out map[string]df133Producer
	df133OK(t, json.Unmarshal(b, &out))
	if len(out) < 26 {
		t.Fatalf("%d producers", len(out))
	}
	return out
}

func df133SHA(t testing.TB, s string) [32]byte {
	t.Helper()
	sum, err := decodeHexSHA256(s)
	df133OK(t, err)
	return sum
}

// df133Memory returns the recipe of sp, its checkpoints in memory and the whole object.
func df133Memory(t testing.TB, sp *SourceSpec) (*srcRecipe, srcStates, []byte) {
	t.Helper()
	r, err := sp.recipe()
	df133OK(t, err)
	var parts [][]byte
	df133OK(t, r.checkpoints(func() error { return nil }, func(b []byte) error { parts = append(parts, bytes.Clone(b)); return nil }))
	if len(parts) != r.parts {
		t.Fatalf("%d checkpoint parts, recipe says %d", len(parts), r.parts)
	}
	for i, p := range parts {
		if int64(len(p)) != r.partSize(i) {
			t.Fatalf("part %d is %d bytes, recipe says %d", i, len(p), r.partSize(i))
		}
	}
	states := func(first int, k int64, st *[srcMTWords]uint32) error {
		return srcLoadState(parts[first+int(k/srcMTPerPart)], k%srcMTPerPart, st)
	}
	out := make([]byte, r.size)
	df133OK(t, r.read(out, 0, states))
	return r, states, out
}

// Every description yields the bytes its producer wrote, whole and from any offset, and survives its encoding.
func TestDF133Producers(t *testing.T) {
	for name, p := range df133Producers(t) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, states, all := df133Memory(t, &p.Source)
			if r.size != p.Size || sha256.Sum256(all) != df133SHA(t, p.SHA256) {
				t.Fatalf("%d bytes differ from the producer's %d", r.size, p.Size)
			}
			enc := r.marshal()
			back, err := srcUnmarshal(enc)
			df133OK(t, err)
			rnd := rand.New(rand.NewPCG(133, uint64(len(name))))
			for i := range 200 {
				off := rnd.Int64N(r.size)
				n := min(1+rnd.Int64N(1<<(1+i%17)), r.size-off)
				got := make([]byte, n)
				df133OK(t, back.read(got, off, states))
				if !bytes.Equal(got, all[off:off+n]) {
					t.Fatalf("range %d+%d differs", off, n)
				}
			}
			for i := range enc { // no truncation parses
				if _, err := srcUnmarshal(enc[:i]); err == nil {
					t.Fatalf("recipe cut to %d of %d bytes accepted", i, len(enc))
				}
			}
		})
	}
}

// Known answers of the algorithms themselves: Random123 kat_vectors for Philox4x64-10, the reference
// mt19937ar.out seed state's 10000th draw (C++ [rand.predef]: 4123659995 for seed 5489), and Go's own PCG.
func TestDF133KnownAnswers(t *testing.T) {
	philox := func(c [4]uint64, k0, k1 uint64) (o [4]uint64) {
		var b [32]byte
		srcPhiloxBlock(b[:], &c, k0, k1)
		for i := range o {
			o[i] = binary.LittleEndian.Uint64(b[8*i:])
		}
		return o
	}
	ones := uint64(math.MaxUint64)
	for _, x := range []struct {
		c      [4]uint64
		k0, k1 uint64
		want   [4]uint64
	}{
		{want: [4]uint64{0x16554d9eca36314c, 0xdb20fe9d672d0fdc, 0xd7e772cee186176b, 0x7e68b68aec7ba23b}},
		{[4]uint64{ones, ones, ones, ones}, ones, ones, [4]uint64{0x87b092c3013fe90b, 0x438c3c67be8d0224, 0x9cc7d7c69cd777b6, 0xa09caebf594f0ba0}},
		{[4]uint64{0x243f6a8885a308d3, 0x13198a2e03707344, 0xa4093822299f31d0, 0x082efa98ec4e6c89}, 0x452821e638d01377, 0xbe5466cf34e90c6c,
			[4]uint64{0xa528f45403e61d95, 0x38c72dbd566e9788, 0xa5a1610e72fd18b5, 0x57bd43b5e52b7fe6}},
	} {
		if got := philox(x.c, x.k0, x.k1); got != x.want {
			t.Fatalf("philox4x64-10 %x: %x", x.c, got)
		}
	}
	g := srcSeg{kind: srcRandom, gen: srcMT19937, n: 40000, mt: new([srcMTWords]uint32), mtPos: srcMTWords}
	g.mt[0] = 5489
	for i := uint32(1); i < srcMTWords; i++ {
		g.mt[i] = 1812433253*(g.mt[i-1]^g.mt[i-1]>>30) + i
	}
	out := make([]byte, 40000)
	df133OK(t, g.read(out, 0, nil))
	if v := binary.LittleEndian.Uint32(out[39996:]); v != 4123659995 {
		t.Fatalf("mt19937 draw 10000 is %d", v)
	}
	// Go's own math/rand/v2 PCG, by jumps of every length.
	pcg := rand.NewPCG(11, 22)
	want := make([]byte, 8*1000)
	for i := range 1000 {
		binary.LittleEndian.PutUint64(want[8*i:], pcg.Uint64())
	}
	r, states, got := df133Memory(t, &SourceSpec{Segments: []SourceSegment{{Bytes: 8000, Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{"0x000000000000000b0000000000000016"}}}}})
	if !bytes.Equal(got, want) {
		t.Fatal("gopcg differs from math/rand/v2")
	}
	for i := range int64(1000) {
		df133OK(t, r.read(got[:8], 8*i, states))
		if !bytes.Equal(got[:8], want[8*i:8*i+8]) {
			t.Fatalf("gopcg jump %d", i)
		}
	}
}

// Tables against a direct element loop over every type, with repeats, cycles, wrap-around and unaligned skips.
func TestDF133Tables(t *testing.T) {
	r := rand.New(rand.NewPCG(133, 1))
	types := []string{"|u1", "<i2", ">u2", "<u4", ">i4", "<i8", ">u8", "<f4", ">f4", "<f8", ">f8", "<f4d", ">f4d"}
	for i := range 400 {
		row := 1 + r.IntN(40)
		tb := &SourceTable{Row: row, Template: make([]byte, row)}
		for j := range tb.Template {
			tb.Template[j] = byte(r.Uint32())
		}
		var puts []func(b []byte, i int64)
		for range r.IntN(4) {
			ty := types[r.IntN(len(types))]
			f := SourceField{Type: ty[:3], Repeat: 1 + int64(r.IntN(5))*int64(r.IntN(2)), Cycle: int64(r.IntN(2) * r.IntN(9))}
			w := int(ty[2] - '0')
			if w > row {
				continue
			}
			f.At = r.IntN(row - w + 1)
			if ty[1] == 'f' {
				a, s := r.NormFloat64()*100, r.NormFloat64()
				if len(ty) == 4 {
					f.Compute = "f8"
				} else if w == 4 {
					a, s = float64(float32(a)), float64(float32(s))
				}
				f.Start, f.Step = sourceNum(fmt.Sprint(a)), sourceNum(fmt.Sprint(s))
				puts = append(puts, func(b []byte, i int64) {
					q := i / max(f.Repeat, 1)
					if f.Cycle > 0 {
						q %= f.Cycle
					}
					v := math.Float64bits(float64(float64(q)*s) + a)
					switch {
					case len(ty) == 4:
						v = uint64(math.Float32bits(float32(float64(float64(q)*s) + a)))
					case w == 4:
						v = uint64(math.Float32bits(float32(float32(q)*float32(s)) + float32(a)))
					}
					df133Put(b[f.At:], v, w, ty[0] == '>')
				})
			} else {
				a, s := int64(r.Uint64()), int64(r.IntN(9)-4)
				if w < 8 {
					a >>= 64 - 8*w + 1
				}
				f.Start, f.Step = sourceNum(fmt.Sprint(a)), sourceNum(fmt.Sprint(s))
				puts = append(puts, func(b []byte, i int64) {
					q := i / max(f.Repeat, 1)
					if f.Cycle > 0 {
						q %= f.Cycle
					}
					df133Put(b[f.At:], uint64(a+q*s), w, ty[0] == '>')
				})
			}
			tb.Fields = append(tb.Fields, f)
		}
		skip, n := r.Int64N(5000), 1+r.Int64N(3000)
		if i%10 == 0 {
			n = 300_000 // past a two-byte counter's wrap
		}
		var want []byte
		for i := skip / int64(row); int64(len(want)) < n+int64(row); i++ {
			b := slices.Clone(tb.Template)
			for _, put := range puts {
				put(b, i)
			}
			want = append(want, b...)
		}
		want = want[skip%int64(row):][:n]
		_, _, got := df133Memory(t, &SourceSpec{Segments: []SourceSegment{{Bytes: n, Skip: skip, Table: tb}}})
		if !bytes.Equal(got, want) {
			t.Fatalf("table %d differs: %+v skip %d bytes %d", i, tb, skip, n)
		}
	}
}

func df133Put(b []byte, v uint64, w int, big bool) {
	for i := range w {
		k := i
		if big {
			k = w - 1 - i
		}
		b[i] = byte(v >> (8 * k))
	}
}

// Descriptions and recipes outside the format's bounds are refused before any byte is generated.
func TestDF133Refusals(t *testing.T) {
	huge := fmt.Sprint(srcMaxSize + 1)
	pcg := `"generator":"pcg64","state":["1"],"inc":"3"`
	for _, bad := range []string{
		`{}`, `{"segments":[]}`, `{"segments":[{}]}`,
		`{"segments":[{"bytes":8}]}`,
		`{"segments":[{"literal":"QUJD","bytes":4}]}`,
		`{"segments":[{"literal":"QUJD","skip":1}]}`,
		`{"segments":[{"bytes":-1,"table":{"row":8}}]}`,
		`{"segments":[{"bytes":` + huge + `,"table":{"row":8}}]}`,
		`{"segments":[{"bytes":9223372036854775807,"skip":9223372036854775807,"table":{"row":8}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":0}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":5000}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":2,"template":"QUJD"}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"at":1,"type":"<u8"}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<f2"}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<u3"}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<f8","start":"NaN"}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<f4","start":0.1}]}}]}`, // 0.1 is no binary32
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<f8","compute":"f8"}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<u8","repeat":-1}]}}]}`,
		`{"segments":[{"bytes":8,"table":{"row":8,"fields":[{"type":"<u8","start":"340282366920938463463374607431768211456"}]}}]}`,
		`{"segments":[{"bytes":8,"random":{"generator":"chacha8","state":["1"]}}]}`,
		`{"segments":[{"bytes":8,"random":{"generator":"pcg64","state":["1"],"inc":"2"}}]}`, // an even increment is no PCG
		`{"segments":[{"bytes":8,"random":{"generator":"mt19937","state":["1"]}}]}`,
		`{"segments":[{"bytes":8,"random":{` + pcg + `,"as":"<f2"}}]}`,
		`{"segments":[{"bytes":8,"random":{` + pcg + `,"low":1}}]}`,
		`{"segments":[{"bytes":8,"random":{` + pcg + `},"table":{"row":8}}]}`,
	} {
		var sp SourceSpec
		if err := json.Unmarshal([]byte(bad), &sp); err != nil {
			continue
		}
		if _, err := sp.recipe(); !errors.Is(err, errSource) {
			t.Errorf("%s: %v", bad, err)
		}
	}
	// limits on the number of segments and the literal bytes
	many := SourceSpec{Segments: slices.Repeat([]SourceSegment{{Literal: []byte("x")}}, srcMaxSegments+1)}
	if _, err := many.recipe(); !errors.Is(err, errSource) {
		t.Error("too many segments accepted")
	}
	if _, err := (&SourceSpec{Segments: []SourceSegment{{Literal: make([]byte, srcMaxLiteral+1)}}}).recipe(); !errors.Is(err, errSource) {
		t.Error("an oversized literal accepted")
	}
	// a version or segment kind of a later build is unsupported, not corrupt
	r, _, _ := df133Memory(t, &SourceSpec{Segments: []SourceSegment{{Bytes: 100, Table: &SourceTable{Row: 4}}}})
	enc := r.marshal()
	for at, v := range map[int]byte{4: 2, 6: 9} {
		b := bytes.Clone(enc)
		b[at] = v
		if _, err := srcUnmarshal(b); !errors.Is(err, errRepUnsupported) {
			t.Errorf("byte %d = %d: %v", at, v, err)
		}
	}
	// no reader accepts a second spelling of the same recipe
	b := append(bytes.Clone(enc[:5]), 0x81, 0x00)
	if _, err := srcUnmarshal(append(b, enc[6:]...)); err == nil {
		t.Error("a non-minimal varint accepted")
	}
}

func FuzzDF133Recipe(f *testing.F) {
	for _, p := range df133Producers(f) {
		if r, err := p.Source.recipe(); err == nil {
			f.Add(r.marshal())
		}
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := srcUnmarshal(b)
		if err != nil {
			return
		}
		if !bytes.Equal(r.marshal(), b) {
			t.Fatal("accepted a recipe it does not write")
		}
		if r.parts > 0 {
			return
		}
		// any two reads of the same bytes agree
		n := min(r.size, 9000)
		off := (r.size - n) / 2
		all := make([]byte, n)
		df133OK(t, r.read(all, off, nil))
		for _, k := range []int64{1, n / 3, n / 2, n - 1} {
			part := make([]byte, n-k)
			df133OK(t, r.read(part, off+k, nil))
			if !bytes.Equal(part, all[k:]) {
				t.Fatalf("reads from %d and %d disagree", off, off+k)
			}
		}
	})
}

// df133Post sends a declaration to l's store through the server.
func df133Post(t testing.TB, l *authLab, req sourceRequest) (sourceResponse, error) {
	t.Helper()
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	ts := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
	defer ts.Close()
	req.Version, req.Bucket = srcVersionAPI, cmp.Or(req.Bucket, "b")
	return postSource(syncClientConfig{Endpoint: ts.URL, Bucket: req.Bucket, Key: req.Key, Region: defaultRegion, Creds: creds}, &req)
}

func df133Sum(b []byte) []byte { s := sha256.Sum256(b); return s[:] }

func df133OK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func df133Kind(t testing.TB, l *authLab, sum [32]byte) (*authRecord, repKind) {
	t.Helper()
	rec, err := l.s.authLoad(sum)
	df133OK(t, err)
	if rec == nil || rec.Form != authFormRep {
		return rec, 0
	}
	src := l.s.newRepSource(rec.Root.Descs, nil)
	defer src.close()
	rep, err := (&repEnv{Src: src, Limits: repProdLimits}).loadRep(rec.Root.Rep)
	df133OK(t, err)
	return rec, rep.Kind
}

// The native life of declared sources: created from the description alone or adopted for stored objects, equal to an
// upload in every S3 property, exact across reopen, reclaim, optimization, transfer, deletion and gc.
func TestDF133Lifecycle(t *testing.T) {
	dfPackDeflate(t) // numeric records make the small sequences here cheaper than a source
	l := newAuthLab(t)
	ps := df133Producers(t)
	zeros, small := make([]byte, 3<<20), make([]byte, 2000)
	ps["zeros"] = df133Producer{Size: 3 << 20, SHA256: hex.EncodeToString(df133Sum(zeros)), Source: SourceSpec{Segments: []SourceSegment{{Bytes: 3 << 20, Table: &SourceTable{Row: 1}}}}}
	for i := range small {
		small[i] = byte(i)
	}
	ps["small"] = df133Producer{Size: 2000, SHA256: hex.EncodeToString(df133Sum(small)), Source: SourceSpec{Segments: []SourceSegment{{Bytes: 2000, Table: &SourceTable{Row: 1, Fields: []SourceField{{Type: "|u1", Step: "1"}}}}}}}
	names := slices.Sorted(maps.Keys(ps))
	bytesOf := map[string][]byte{}
	ordinary := map[string]bool{"zeros": true, "small": true} // their own chunks cost no more
	for i, name := range names {
		p := ps[name]
		_, _, all := df133Memory(t, &p.Source)
		bytesOf[name] = all
		req := sourceRequest{Key: name, SHA256: p.SHA256, Source: p.Source}
		if i%2 == 1 { // adopt
			_, err := l.s.PutObject("b", name, all, "text/x-made", map[string]string{"k": "v"})
			df133OK(t, err)
			req.Adopt = true
		} else {
			req.ContentType, req.Metadata = "text/x-made", map[string]string{"k": "v"}
		}
		before := manifestV1{}
		if req.Adopt {
			before = l.man(name)
		}
		resp, err := df133Post(t, l, req)
		df133OK(t, err)
		if want := map[bool]string{true: "ordinary", false: "source"}[ordinary[name]]; resp.Stored != want {
			t.Fatalf("%s stored as %s (%d source bytes), want %s", name, resp.Stored, resp.SourceBytes, want)
		}
		if _, k := df133Kind(t, l, sha256.Sum256(all)); (k == repKindSource) == ordinary[name] {
			t.Fatalf("%s: authority kind %d", name, k)
		}
		l.want[name] = all
		man := l.man(name)
		etag := md5.Sum(all)
		if man.ETag != hex.EncodeToString(etag[:]) || resp.ETag != man.ETag || man.TotalLength != int64(len(all)) || man.ContentType != "text/x-made" || len(man.Metadata) != 1 {
			t.Fatalf("%s: manifest %+v", name, man)
		}
		if req.Adopt && (man.ManifestUUID != before.ManifestUUID || man.VersionID != before.VersionID) {
			t.Fatalf("%s: adoption changed the object's version", name)
		}
		// the chunk list is an upload's, so sync, diff and dedup against ordinary copies see the same object
		ref, err := l.s.PutObject("b", "ref", all, "", nil)
		df133OK(t, err)
		_ = ref
		if !slices.Equal(man.Chunks, l.man("ref").Chunks) {
			t.Fatalf("%s: chunk list differs from an upload's", name)
		}
		// declaring again changes nothing
		again, err := df133Post(t, l, req)
		df133OK(t, err)
		if !again.Unchanged || again.VersionID != man.VersionID {
			t.Fatalf("%s: a repeated declaration published %+v", name, again)
		}
	}
	df133OK(t, l.s.DeleteObject("b", "ref"))
	if !slices.Contains(l.s.formatSnapshot().Features, sourceFeature) {
		t.Fatal("source1 not raised")
	}
	l.exact("declared")
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
	// the planner keeps a source: nothing it can build is smaller
	arc := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive"}
	if rep := l.optimize(arc); rep.Failed != 0 {
		t.Fatalf("optimize: %d failed", rep.Failed)
	}
	for _, name := range names {
		if _, k := df133Kind(t, l, sha256.Sum256(bytesOf[name])); (k == repKindSource) == ordinary[name] {
			t.Errorf("%s: kind %d after optimization", name, k)
		}
	}
	l.exact("optimized")
	// transfer: native to a peer that knows sources, refused for one that does not
	name := "py-mt-randbytes" // with checkpoint components
	sum := sha256.Sum256(bytesOf[name])
	var wire bytes.Buffer
	df133OK(t, l.s.ExportAuthorityClosureFor(sum, l.s.AuthorityCaps(), nil, &wire))
	if wire.Len() > 20<<10 {
		t.Fatalf("closure of %d bytes", wire.Len())
	}
	old := l.s.AuthorityCaps()
	old.Features = slices.DeleteFunc(slices.Clone(old.Features), func(f string) bool { return f == sourceFeature })
	if err := l.s.ExportAuthorityClosureFor(sum, old, nil, io.Discard); err == nil {
		t.Fatal("a source exported to a peer without the feature")
	}
	dst := newAuthLab(t)
	df133OK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	if !slices.Contains(dst.s.formatSnapshot().Features, sourceFeature) {
		t.Fatal("the importing store did not raise source1")
	}
	dst.put(name, bytesOf[name])
	dst.exact("imported")
	dst.verifyOK("imported")
	// deletion: records and checkpoints go with the last version
	for _, name := range names[2:] {
		df133OK(t, l.s.DeleteObject("b", name))
		delete(l.want, name)
	}
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("deleted")
	l.verifyOK("deleted")
	for _, name := range names[2:] {
		if rec, _ := df133Kind(t, l, sha256.Sum256(bytesOf[name])); rec != nil {
			t.Fatalf("%s: the record outlived its object", name)
		}
	}
	// revert writes ordinary chunks again
	first := sha256.Sum256(bytesOf[names[0]])
	df133OK(t, l.s.AuthorityRevert(first))
	if rec, _ := df133Kind(t, l, first); rec != nil && rec.Form == authFormRep {
		t.Fatal("revert left the source")
	}
	l.exact("reverted")
	l.verifyOK("reverted")
}

// A declaration that does not generate the named object, or cannot be published as asked, changes nothing.
func TestDF133DeclarationRefused(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["numpy-pcg64-bytes"]
	_, _, all := df133Memory(t, &p.Source)
	l.put("have", all)
	l.put("other", all[:1000])
	wrong := p.Source
	wrong.Segments = slices.Clone(wrong.Segments)
	wrong.Segments[0].Skip = 1
	short := p.Source
	short.Segments = slices.Clone(short.Segments)
	short.Segments[0].Bytes--
	for what, c := range map[string]struct {
		req  sourceRequest
		code string
	}{
		"wrong bytes":        {sourceRequest{Key: "new", SHA256: p.SHA256, Source: wrong}, "SourceMismatch"},
		"wrong size":         {sourceRequest{Key: "new", SHA256: p.SHA256, Source: short}, "SourceMismatch"},
		"wrong bytes, adopt": {sourceRequest{Key: "have", SHA256: p.SHA256, Source: wrong, Adopt: true}, "SourceMismatch"},
		"other object":       {sourceRequest{Key: "other", SHA256: p.SHA256, Source: p.Source, Adopt: true}, "SourceMismatch"},
		"zeros, adopt":       {sourceRequest{Key: "have", SHA256: p.SHA256, Source: SourceSpec{Segments: []SourceSegment{{Bytes: p.Size, Table: &SourceTable{Row: 1}}}}, Adopt: true}, "SourceMismatch"},
		"absent object":      {sourceRequest{Key: "new", SHA256: p.SHA256, Source: p.Source, Adopt: true}, "NoSuchKey"},
		"absent bucket":      {sourceRequest{Bucket: "nope", Key: "new", SHA256: p.SHA256, Source: p.Source}, "NoSuchBucket"},
		"no digest":          {sourceRequest{Key: "new", Source: p.Source}, "InvalidArgument"},
		"no source":          {sourceRequest{Key: "new", SHA256: p.SHA256}, "InvalidSource"},
		"adopt with fields":  {sourceRequest{Key: "have", SHA256: p.SHA256, Source: p.Source, Adopt: true, ContentType: "x"}, "InvalidArgument"},
	} {
		if _, err := df133Post(t, l, c.req); err == nil || !strings.Contains(err.Error(), c.code) {
			t.Errorf("%s: %v, want %s", what, err, c.code)
		}
	}
	if _, _, err := l.s.HeadObject("b", "new"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("a refused declaration published an object: %v", err)
	}
	if _, k := df133Kind(t, l, sha256.Sum256(all)); k == repKindSource {
		t.Fatal("a refused declaration published a record")
	}
	// a failed precondition leaves the key alone, and the source it proved is collected
	if _, err := df133Post(t, l, sourceRequest{Key: "other", SHA256: p.SHA256, Source: p.Source, ExpectAbsent: true}); err == nil || !strings.Contains(err.Error(), "PreconditionFailed") {
		t.Fatalf("expect_absent on an existing key: %v", err)
	}
	df133OK(t, l.s.DeleteObject("b", "have"))
	delete(l.want, "have")
	l.exact("refused")
	l.verifyOK("refused")
	// an unknown field may change what is meant: refused, never ignored
	srv, signer := newTestServerAndSignerFor(t, l.s)
	body := []byte(`{"source_version":1,"bucket":"b","key":"new","object_sha256":"` + p.SHA256 + `","source":{"segments":[{"bytes":8,"table":{"row":8,"stride":2}}]}}`)
	req, path, _ := mustAuthTestRequest("POST", zeros3SourcePath, body)
	signTestRequest(t, req, signer, path, "", body, time.Now(), nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("unknown field: %d %s", w.Code, w.Body)
	}
	// canceled work publishes nothing
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := l.s.declareSource(ctx, &p.Source, df133SHA(t, p.SHA256), false); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
}

// A build that would generate other bytes, and damaged checkpoints, fail closed; gc still walks the record.
func TestDF133FailsClosed(t *testing.T) {
	l := newAuthLab(t)
	ps := df133Producers(t)
	p := ps["numpy-mt-f8"]
	_, err := df133Post(t, l, sourceRequest{Key: "mt", SHA256: p.SHA256, Source: p.Source})
	df133OK(t, err)
	sum := df133SHA(t, p.SHA256)
	rec, _ := df133Kind(t, l, sum)
	src := l.s.newRepSource(nil, nil)
	rep, err := (&repEnv{Src: src, Limits: repProdLimits}).loadRep(rec.Root.Rep)
	src.close()
	df133OK(t, err)
	call := func(rep *repObject) *repCall {
		env := &repEnv{Src: l.s.newRepSource(nil, nil), Limits: repProdLimits}
		return env.call(rec.Root.Rep, rep, 1, nil, io.Discard)
	}
	if _, _, err := newSrcSeek(call(rep)); err != nil {
		t.Fatal(err)
	}
	drift := *rep
	drift.Recipe = bytes.Clone(rep.Recipe)
	drift.Recipe[len(drift.Recipe)-1] ^= 1
	if _, _, err := newSrcSeek(call(&drift)); !errors.Is(err, errRepMismatch) {
		t.Fatalf("another probe digest: %v", err)
	}
	if err := (repSourceDecoder{}).Expand(call(&drift), nil); err != nil {
		t.Fatalf("reachability depends on the generator: %v", err)
	}
	for what, change := range map[string]func(*repObject){
		"no checkpoints": func(r *repObject) { r.Members = nil },
		"one more":       func(r *repObject) { r.Members = append(slices.Clone(r.Members), r.Members[0]) },
		"size":           func(r *repObject) { r.Size++ },
		"part size":      func(r *repObject) { r.Members = slices.Clone(r.Members); r.Members[0].Size-- },
	} {
		x := *rep
		change(&x)
		if _, err := srcOf(&x); !errors.Is(err, errSource) {
			t.Errorf("%s: %v", what, err)
		}
	}
	// lose the checkpoint component: reads that need it fail, others serve, verify reports it
	all := bytes.Clone(repReadAll(t, l.s, l.man("mt"), byteRange{0, p.Size - 1}))
	l.want["mt"] = all
	l.reclaim()
	l.close()
	df133Damage(t, l.dir, rep.Members[0].SHA)
	l.open()
	rd := l.s.openObjectReader(l.man("mt"), byteRange{p.Size - 4096, p.Size - 1})
	for {
		b, err := rd.next()
		if err != nil {
			if err == io.EOF {
				t.Fatal("a range over a damaged checkpoint succeeded")
			}
			break
		}
		if !bytes.Contains(all, b) {
			t.Fatal("wrong bytes served")
		}
	}
	rd.close()
	res, err := l.s.Verify(true)
	if err == nil && res.OK() {
		t.Fatal("deep verify passed over a damaged checkpoint")
	}
}

// df133Damage flips a byte of every stored copy of the component named sum.
func df133Damage(t *testing.T, dir string, sum [32]byte) {
	t.Helper()
	s, err := OpenStore(dir)
	df133OK(t, err)
	data, err := s.casRead(sum)
	df133OK(t, err)
	s.Close()
	needle := data[100:164]
	hit := 0
	df133OK(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if i := bytes.Index(b, needle); i >= 0 {
			hit++
			b[i] ^= 0xff
			os.Chmod(p, 0o644)
			return os.WriteFile(p, b, 0o644)
		}
		return nil
	}))
	if hit == 0 {
		t.Fatal("the component was not found on disk")
	}
}

// A crash between the record and the object's commit leaves an unnamed record that gc retires; the retry publishes.
func TestDF133CrashBeforeCommit(t *testing.T) {
	p := df133Producers(t)["py-mt-randbytes"]
	sum := df133SHA(t, p.SHA256)
	for _, hook := range []string{hookAuthAfterFormat, hookAuthPublished, hookPublicationPrepared, hookAfterManifestPublished} {
		t.Run(hook, func(t *testing.T) {
			l := newAuthLab(t)
			fired := false
			func() {
				defer func() { recover() }()
				withTestHook(t, func(at string) {
					if at == hook {
						fired = true
						panic(simulatedCrash{hook})
					}
				})
				obj, err := l.s.declareSource(context.Background(), &p.Source, sum, false)
				df133OK(t, err)
				man := buildManifestV1FromRefs(obj.chunks, obj.size, sum, hex.EncodeToString(obj.md5[:]), "", nil)
				_, _, err = l.s.publish(publicationIntent{bucket: "b", key: "k", man: man, idempotent: true})
				df133OK(t, err)
			}()
			testHook = nil
			if !fired {
				t.Fatal("the hook is not on this path")
			}
			l.close()
			l.open()
			if _, _, err := l.s.HeadObject("b", "k"); !errors.Is(err, errNoSuchKey) {
				t.Fatalf("visible after the crash: %v", err)
			}
			l.reclaim()
			l.verifyOK("after crash")
			if rec, _ := df133Kind(t, l, sum); rec != nil {
				t.Fatal("gc kept an unnamed source")
			}
			_, err := df133Post(t, l, sourceRequest{Key: "k", SHA256: p.SHA256, Source: p.Source})
			df133OK(t, err)
			if got := sha256.Sum256(l.read("k", byteRange{0, p.Size - 1})); got != sum {
				t.Fatal("retry differs")
			}
		})
	}
}

// Declarations of one object racing with each other and with maintenance publish one readable body.
func TestDF133Concurrent(t *testing.T) {
	l := newAuthLab(t)
	ps := df133Producers(t)
	var wg sync.WaitGroup
	for i := range 12 {
		name := []string{"dump-mixed", "numpy-pcg64-f4", "py-mt-stream-r2"}[i%3]
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := ps[name]
			r, err := df133Post(t, l, sourceRequest{Key: name, SHA256: p.SHA256, Source: p.Source})
			if err != nil || r.Stored != "source" {
				t.Errorf("%s: %+v %v", name, r, err)
			}
		}()
	}
	wg.Wait()
	for _, name := range []string{"dump-mixed", "numpy-pcg64-f4", "py-mt-stream-r2"} {
		_, _, l.want[name] = df133Memory(t, new(ps[name].Source))
	}
	l.exact("raced")
	l.verifyOK("raced")
}

// A declared source is an ordinary body record: the planner takes it as the base of an edited version, which reads it
// by range and keeps it alive after its own object is gone. A source nothing names any more is collected.
func TestDF133SourceAsBase(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["numpy-pcg64-f8"]
	_, err := df133Post(t, l, sourceRequest{Key: "sim/v1", SHA256: p.SHA256, Source: p.Source})
	df133OK(t, err)
	_, _, all := df133Memory(t, &p.Source)
	edited := bytes.Clone(all)
	copy(edited[500_000:], "calibrated by hand")
	edited = slices.Insert(edited, 900_000, []byte("one more row")...)
	l.put("sim/v2", edited)
	base := df133SHA(t, p.SHA256)
	rep := l.optimize(OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive"})
	if rep.Failed != 0 {
		t.Fatalf("optimize: %d failed", rep.Failed)
	}
	rec, _ := df133Kind(t, l, sha256.Sum256(edited))
	if rec == nil || rec.Form != authFormDelta || len(rec.Bases) != 1 || rec.Bases[0].SHA != base {
		t.Fatalf("the edited version is not a delta over the source: %+v", rec)
	}
	if _, k := df133Kind(t, l, base); k != repKindSource {
		t.Fatalf("base kind %d", k)
	}
	l.want["sim/v1"] = all
	l.exact("optimized")
	df133OK(t, l.s.DeleteObject("b", "sim/v1"))
	delete(l.want, "sim/v1")
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("base object deleted")
	l.verifyOK("base object deleted")
	os.RemoveAll(filepath.Join(l.dir, rgPlanCacheDir)) // disposable
	if n := dirBytes(t, l.dir); n > 64<<10 {
		t.Fatalf("%d bytes hold an edit of a declared source", n)
	}
	df133OK(t, l.s.DeleteObject("b", "sim/v2"))
	delete(l.want, "sim/v2")
	l.s.maintPruneHistory(0)
	l.reclaim()
	if rec, _ := df133Kind(t, l, base); rec != nil {
		t.Fatal("the base outlived its last dependent")
	}
}

// Replication between servers: a closure moves the recipe, not the bytes; without it, and through a bundle, the chunks
// are read from the source and arrive as ordinary content.
func TestDF133Transfer(t *testing.T) {
	l := newAuthLab(t)
	ps := df133Producers(t)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	from := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
	defer from.Close()
	names := []string{"mesh-xyz-f8", "py-mt-stream-r2", "dump-mixed"}
	for _, n := range names {
		_, err := df133Post(t, l, sourceRequest{Key: n, SHA256: ps[n].SHA256, Source: ps[n].Source})
		df133OK(t, err)
		_, _, l.want[n] = df133Memory(t, new(ps[n].Source))
	}
	for _, native := range []bool{true, false} {
		dst := newAuthLab(t)
		to := httptest.NewServer(NewServer(dst.s, creds, defaultRegion))
		_, err := replicateNamespace(namespaceReplicateConfig{
			Source: syncClientConfig{Endpoint: from.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
			Dest:   syncClientConfig{Endpoint: to.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
			Out:    io.Discard, Workers: 2, PreferAuthority: native, NativeBatch: true,
		})
		df133OK(t, err)
		to.Close()
		dst.want = l.want
		dst.exact("replicated")
		dst.verifyOK("replicated")
		for _, n := range names {
			if _, k := df133Kind(t, dst, df133SHA(t, ps[n].SHA256)); (k == repKindSource) != native && os.Getenv("ZEROS3_G1_RETIRE_ALL") == "" {
				t.Errorf("%s: kind %d, closure %v", n, k, native)
			}
		}
	}
}
