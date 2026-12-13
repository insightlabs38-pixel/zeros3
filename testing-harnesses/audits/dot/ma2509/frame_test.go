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

func ma2509Encode(x nativeBatchEnvelope[syncCommitRequest]) ([]byte, error) {
	var refs int
	for _, q := range x.Items {
		if len(q.Chunks) > math.MaxInt-refs {
			return json.Marshal(x)
		}
		refs += len(q.Chunks)
	}
	if refs < 512 {
		return json.Marshal(x)
	}
	type header struct {
		raw []byte
		end int
	}
	heads := make([]header, len(x.Items))
	const rowStart = "{\"sha256\":\""
	const rowMid = "\",\"length\":"
	const perRow = len(rowStart) + 64 + len(rowMid) + 9 + 2
	if refs > (math.MaxInt-64)/perRow {
		return json.Marshal(x)
	}
	size := 64 + refs*perRow
	needle := []byte("\"chunks\":[]")
	for i, q := range x.Items {
		body := q.Chunks
		if len(body) > 0 {
			q.Chunks = []syncChunkDescriptor{}
			for _, d := range body {
				if len(d.SHA256) != 64 || d.Length < 0 || d.Length > 999999999 {
					return json.Marshal(x)
				}
				for j := range len(d.SHA256) {
					c := d.SHA256[j]
					if (c < '0' || c > '9') && ((c|32) < 'a' || (c|32) > 'f') {
						return json.Marshal(x)
					}
				}
			}
		}
		z, e := json.Marshal(q)
		if e != nil {
			return nil, e
		}
		if len(z) >= math.MaxInt-size {
			return json.Marshal(x)
		}
		size += len(z) + 1
		h := header{raw: z, end: -1}
		if len(body) > 0 {
			i := bytes.Index(z, needle)
			if i < 0 || bytes.Index(z[i+len(needle):], needle) >= 0 {
				return json.Marshal(x)
			}
			h.end = i + len(needle) - 1
		}
		heads[i] = h
	}
	out := make([]byte, 0, size)
	out = append(out, "{\"version\":"...)
	out = strconv.AppendInt(out, int64(x.Version), 10)
	out = append(out, ",\"items\":["...)
	for i, h := range heads {
		if i > 0 {
			out = append(out, ',')
		}
		if h.end < 0 {
			out = append(out, h.raw...)
			continue
		}
		out = append(out, h.raw[:h.end]...)
		for j, d := range x.Items[i].Chunks {
			if j > 0 {
				out = append(out, ',')
			}
			out = append(out, rowStart...)
			out = append(out, d.SHA256...)
			out = append(out, rowMid...)
			out = strconv.AppendInt(out, d.Length, 10)
			out = append(out, '}')
		}
		out = append(out, h.raw[h.end:]...)
	}
	return append(out, ']', '}'), nil
}
func ma2509Input(n, rows int, release bool) nativeBatchEnvelope[syncCommitRequest] {
	var desc []syncChunkDescriptor
	if release {
		b, e := os.ReadFile(os.Getenv("MA2509_FIXTURE"))
		if e != nil || len(b)%36 != 0 {
			panic(fmt.Sprint(e))
		}
		for i := 0; i < len(b); i += 36 {
			desc = append(desc, syncChunkDescriptor{hex.EncodeToString(b[i : i+32]), int64(binary.LittleEndian.Uint32(b[i+32:]))})
		}
	} else {
		desc = make([]syncChunkDescriptor, rows)
		for i := range desc {
			desc[i] = syncChunkDescriptor{fmt.Sprintf("%064X", i), int64(4096 + i%32*1024)}
		}
	}
	out := nativeBatchEnvelope[syncCommitRequest]{Version: 3, Items: make([]syncCommitRequest, n)}
	for i := range out.Items {
		out.Items[i] = syncCommitRequest{Protocol: 1, CDC: "cdc", Hash: "sha256", Bucket: "source", Key: fmt.Sprintf("path-%04d/雪", i), ContentType: "text/plain; escaped",
			Metadata: map[string]string{"chunks": "[]", "temp": "<>&\u2029"}, Chunks: desc, IfUnchanged: i%2 == 0, ExpectedETag: "q\"one"}
	}
	return out
}
func insistMA2509(t *testing.T, x nativeBatchEnvelope[syncCommitRequest]) {
	a, e := json.Marshal(x)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ma2509Encode(x)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("wire bytes differ", len(x.Items), len(a), len(b))
	}
}
func TestMA2509Exact(t *testing.T) {
	for _, n := range []int{1, 8, 64} {
		for _, r := range []int{0, 8, 512, 1024} {
			x := ma2509Input(n, r, false)
			insistMA2509(t, x)
			x.Items[0].Chunks = nil
			insistMA2509(t, x)
			if n > 1 && r > 0 {
				x.Items[1].Chunks[0].SHA256 = "weird\"<value\u2029"
				insistMA2509(t, x)
				x.Items[1].Chunks[0].Length = -1
				insistMA2509(t, x)
			}
		}
	}
	insistMA2509(t, nativeBatchEnvelope[syncCommitRequest]{Version: 3})
	insistMA2509(t, ma2509Input(4, 0, true))
}

var ma2509Sink []byte

func TestMA2509Method(t *testing.T) {
	for _, f := range []struct {
		lane string
		n, r int
		real bool
	}{{"small-files", 64, 8, false}, {"mixed", 16, 128, false}, {"large", 8, 4096, false}, {"release", 4, 0, true}} {
		x := ma2509Input(f.n, f.r, f.real)
		for rep := range 4 {
			for j := range 3 {
				arm := (rep + j) % 3
				b := testing.Benchmark(func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						var e error
						if arm == 2 {
							ma2509Sink, e = ma2509Encode(x)
						} else {
							ma2509Sink, e = json.Marshal(x)
						}
						if e != nil {
							b.Fatal(e)
						}
					}
				})
				t.Logf("MA2509 row lane=%s refs=%d rep=%d arm=%d wire=%d ns=%d bytes=%d allocs=%d", f.lane, len(x.Items[0].Chunks), rep, arm, len(ma2509Sink), b.NsPerOp(), b.AllocedBytesPerOp(), b.AllocsPerOp())
			}
		}
	}
}
