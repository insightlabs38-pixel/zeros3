package main

// DF102: read-cost-aware block choice for small records (D74-F). pdEncoder
// keeps the fixed code whenever its stream is not longer in bytes than the
// dynamic one: equal stored bytes, and the reader skips the dynamic header and
// table build (~1-2 us per small record).

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// df102JSON builds a small schema-sharing JSON record.
func df102JSON(r *rand.Rand, n int) []byte {
	words := []string{"alpha", "beta", "gamma", "status", "pending", "done", "region", "west", "east", "order"}
	var b bytes.Buffer
	fmt.Fprintf(&b, `{"id":"%016x","ts":%d,"user":"u%05d","status":%q,"items":[`, r.Uint64(), 1797000000+r.IntN(1e6), r.IntN(50000), words[r.IntN(len(words))])
	for j := 0; b.Len() < n; j++ {
		if j > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"sku":"S%06d","qty":%d,"price":%d.%02d}`, r.IntN(1e6), 1+r.IntN(9), r.IntN(500), r.IntN(100))
	}
	b.WriteString("]}")
	return b.Bytes()
}

// df102CheckChoice codes rec with the incumbent rule and with either code
// forced, and requires the rule's stream to be the shorter in bytes, fixed on
// a tie, decodable by both inflaters. It reports whether the record was a tie.
func df102CheckChoice(t testing.TB, ctx *pdContext, dict, rec []byte) (tie, ok bool) {
	t.Helper()
	var e, f, d pdEncoder
	f.fixedBias, d.fixedBias = 1<<30, -1<<30
	limit := len(rec) + 300
	out, ok := e.Encode(nil, ctx, rec, limit)
	fix, okf := f.Encode(nil, ctx, rec, limit)
	dyn, okd := d.Encode(nil, ctx, rec, limit)
	if !ok || !okf || !okd {
		return false, false
	}
	if fix[0]>>1&3 != 1 || dyn[0]>>1&3 != 2 {
		t.Fatalf("forced codes: block types %d, %d", fix[0]>>1&3, dyn[0]>>1&3)
	}
	want := fix
	if len(dyn) < len(fix) {
		want = dyn
	}
	if !bytes.Equal(out, want) {
		t.Fatalf("record %d B: chose %d B (type %d), fixed %d B, dynamic %d B", len(rec), len(out), out[0]>>1&3, len(fix), len(dyn))
	}
	for _, z := range [][]byte{out, fix, dyn} {
		if got := df44Inflate(t, z, dict, len(rec)); !bytes.Equal(got, rec) {
			t.Fatal("roundtrip mismatch")
		}
	}
	// The limit check still applies to the chosen length.
	if _, ok := e.Encode(nil, ctx, rec, len(out)-1); ok {
		t.Fatalf("a %d-byte stream passed a %d-byte limit", len(out), len(out)-1)
	}
	return len(fix) == len(dyn), true
}

func TestDF102FixedBlockOnByteTie(t *testing.T) {
	r := rand.New(rand.NewPCG(102, 1))
	ctxDict := df102JSON(r, 16<<10)
	ctx := newPDContext(ctxDict)
	ties, n := 0, 0
	for it := range 3000 {
		var rec []byte
		switch it % 3 {
		case 0:
			rec = df102JSON(r, 40+r.IntN(400))
		case 1:
			rec = df44Text(r, 1+r.IntN(packPresetMaxRecord))
		default:
			rec = df102JSON(r, 100+r.IntN(packPresetMaxRecord-200))
		}
		c, d := (*pdContext)(nil), []byte(nil)
		if it%2 == 0 {
			c, d = ctx, ctxDict
		}
		tie, ok := df102CheckChoice(t, c, d, rec)
		if ok {
			n++
		}
		if tie {
			ties++
		}
		// The planner's price is the stored length of the independent coding.
		if c == nil {
			pc := newPackCompressor()
			out, codec := pc.encodeIndependent(rec)
			if want := packDeflateLen(rec); int64(len(out)) != want && !(codec == packCodecRaw && want == int64(len(rec))) {
				t.Fatalf("packPriceLen %d, stored %d (codec %d)", want, len(out), codec)
			}
		}
	}
	if ties == 0 || n < 2000 {
		t.Fatalf("coverage: %d coded, %d ties", n, ties)
	}
	t.Logf("%d records coded, %d byte ties", n, ties)
}

func FuzzDF102BlockChoice(f *testing.F) {
	f.Add([]byte(`{"a":1,"b":"xyz"}`), []byte(`{"a":2,"b":"xyz","c":[1,2,3]}`))
	f.Add([]byte{}, bytes.Repeat([]byte("ab"), 200))
	f.Add([]byte("0123456789"), []byte{0, 1, 2, 3, 255, 254, 9, 9, 9, 9, 9, 9, 9})
	f.Fuzz(func(t *testing.T, dict, rec []byte) {
		if len(rec) == 0 || len(rec) > packPresetMaxRecord || len(dict) > 1<<16 {
			return
		}
		var ctx *pdContext
		if len(dict) > 0 {
			ctx = newPDContext(dict)
		}
		df102CheckChoice(t, ctx, dict, rec)
	})
}

// Lifecycle: small JSON records are compressed by a default maintenance pass
// (context-coded and independent small records), then the store is reopened,
// every object is read whole and by ranges, and deep verify passes. At least
// one stored small record uses the fixed code.
func TestDF102SmallRecordLifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout") // asserts compression of physical raw packs
	dir := t.TempDir()
	r := rand.New(rand.NewPCG(102, 2))
	s, want := df72Segments(t, dir, 900, 0, func(i, _ int) []byte { return df102JSON(r, 60+r.IntN(900)) })
	rep, err := s.maintainOnline(context.Background(), df72TestOpts())
	mustOK(t, err)
	if rep.PacksWritten == 0 {
		t.Fatalf("pass compressed nothing: %+v", rep)
	}
	mustOK(t, s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	for k, b := range want {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("GET %s: %v", k, err)
		}
		lo := int64(r.IntN(len(b)))
		hi := lo + int64(r.IntN(len(b)-int(lo)))
		_, _, got, err = s.GetObjectRange("b", k, byteRange{lo, hi})
		if err != nil || !bytes.Equal(got, b[lo:hi+1]) {
			t.Fatalf("GET %s [%d,%d]: %v", k, lo, hi, err)
		}
	}
	res, err := s.Verify(true)
	mustOK(t, err)
	if !res.OK() {
		t.Fatalf("verify -deep: %+v", res)
	}
	var fixed, dynamic int
	packs, _ := filepath.Glob(filepath.Join(dir, "**", "*.pack"))
	more, _ := filepath.Glob(filepath.Join(dir, "*", "*", "*.pack"))
	for _, p := range append(packs, more...) {
		raw, err := os.ReadFile(p)
		mustOK(t, err)
		scanPackLayout(bytes.NewReader(raw), int64(len(raw)), nil, nil, func(_ uint64, e *packEntry) error {
			if (e.codec == packCodecDeflate || e.codec == packCodecPreset) && e.logical <= packPresetMaxRecord && e.stored > 0 {
				switch raw[e.off] >> 1 & 3 {
				case 1:
					fixed++
				case 2:
					dynamic++
				}
			}
			return nil
		})
	}
	if fixed == 0 || dynamic == 0 {
		t.Fatalf("small records: %d fixed, %d dynamic", fixed, dynamic)
	}
	t.Logf("small records: %d fixed, %d dynamic", fixed, dynamic)
}
