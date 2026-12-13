package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"
)

const rowStart = "{\"sha256\":\""
const rowMiddle = "\",\"length\":"

func ma2489Marshal(r syncCommitRequest) ([]byte, error) {
	xs := r.Chunks
	if len(xs) < 512 {
		return json.Marshal(r)
	}
	for _, x := range xs {
		h := x.SHA256
		if len(h) != 64 || x.Length < 0 || x.Length > 999999999 {
			return json.Marshal(r)
		}
		for i := range len(h) {
			c := h[i]
			if (c < '0' || c > '9') && ((c|32) < 'a' || (c|32) > 'f') {
				return json.Marshal(r)
			}
		}
	}
	h := r
	h.Chunks = []syncChunkDescriptor{}
	prefix, e := json.Marshal(h)
	if e != nil {
		return nil, e
	}
	match := []byte("\"chunks\":[]")
	at := bytes.Index(prefix, match)
	if at < 0 || bytes.Index(prefix[at+len(match):], match) >= 0 {
		return json.Marshal(r)
	}
	end := at + len(match) - 1
	const budget = len(rowStart) + 64 + len(rowMiddle) + 9 + 2
	if len(xs) > (math.MaxInt-len(prefix))/budget {
		return json.Marshal(r)
	}
	raw := make([]byte, 0, len(prefix)+len(xs)*budget)
	raw = append(raw, prefix[:end]...)
	for i, x := range xs {
		if i > 0 {
			raw = append(raw, ',')
		}
		raw = append(raw, rowStart...)
		raw = append(raw, x.SHA256...)
		raw = append(raw, rowMiddle...)
		raw = strconv.AppendInt(raw, x.Length, 10)
		raw = append(raw, '}')
	}
	return append(raw, prefix[end:]...), nil
}
func ma2489Input(shape string, n int) syncCommitRequest {
	d := make([]syncChunkDescriptor, n)
	if shape == "release" {
		b, e := os.ReadFile(os.Getenv("MA2489_FIXTURE"))
		if e != nil || len(b)%36 != 0 {
			panic(fmt.Sprint(e))
		}
		d = d[:0]
		for i := 0; i < len(b); i += 36 {
			d = append(d, syncChunkDescriptor{hex.EncodeToString(b[i : i+32]), int64(binary.LittleEndian.Uint32(b[i+32:]))})
		}
	} else {
		for i := range d {
			k := i
			if shape == "repeat" {
				k = i % 17
			}
			d[i] = syncChunkDescriptor{fmt.Sprintf("%064X", k), int64(4096 + (k%37)*8192)}
		}
	}
	return syncCommitRequest{Protocol: 1, CDC: "d", Hash: "sha256", Bucket: "normal", Key: "slash/雪+<sample>", ContentType: "text/plain; X", Chunks: d,
		Metadata: map[string]string{"&": "\u2028", "with\"quotes": "\"chunks\":[]", "β": "a>b", "!": "\\ escaped"}, ExpectedETag: "\"etag\u2029", ObjectSHA256: "present-test-only", IfUnchanged: true}
}
func insistMA2489(t *testing.T, r syncCommitRequest) {
	a, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ma2489Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("commit JSON bytes changed", len(r.Chunks), len(a), len(b))
	}
}
func TestMA2489Exact(t *testing.T) {
	for _, n := range []int{0, 1, 511, 512, 1024, 8192} {
		r := ma2489Input("unique", n)
		insistMA2489(t, r)
		if n > 0 {
			r.Chunks[n-1].SHA256 = "foo\"\u2029&"
			insistMA2489(t, r)
			r.Chunks[n-1].Length = -1
			insistMA2489(t, r)
		}
	}
	for _, m := range []map[string]string{nil, {}, {"chunks": "[]", "q": "\"chunks\":[]"}} {
		r := ma2489Input("unique", 512)
		r.Metadata = m
		r.ExpectAbsent = true
		r.IfUnchanged = false
		insistMA2489(t, r)
		r.Chunks[0].Length = math.MaxInt64
		insistMA2489(t, r)
	}
	insistMA2489(t, ma2489Input("release", 0))
}

var ma2489Result []byte

func TestMA2489Method(t *testing.T) {
	for _, f := range []struct {
		shape string
		n     int
	}{{"tiny", 32}, {"release", 0}, {"unique", 32768}, {"repeat", 131072}} {
		r := ma2489Input(f.shape, f.n)
		for rep := range 4 {
			for j := range 3 {
				arm := (rep + j) % 3
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						var e error
						if arm == 2 {
							ma2489Result, e = ma2489Marshal(r)
						} else {
							ma2489Result, e = json.Marshal(r)
						}
						if e != nil {
							b.Fatal(e)
						}
					}
				})
				t.Logf("MA2489 row shape=%s refs=%d rep=%d arm=%d wire=%d ns=%d bytes=%d allocs=%d", f.shape, len(r.Chunks), rep, arm, len(ma2489Result), b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
	}
}
