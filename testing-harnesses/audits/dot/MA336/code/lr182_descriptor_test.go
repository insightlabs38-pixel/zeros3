package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func lr182Decode(raw []byte, mode int) (syncObjectDescriptor, error) {
	var d syncObjectDescriptor
	if mode != 0 && len(raw) >= 16384 {
		// A capacity hint only. All syntax, field, and numeric interpretation
		// remains with the standard decoder. Bound speculative storage.
		hint := len(raw) / 94
		if mode == 1 {
			hint = bytes.Count(raw, []byte("{\"sha256\":\""))
		}
		hint = min(hint, len(raw)/80, 32768)
		if hint >= 64 {
			d.Chunks = make([]syncChunkDescriptor, 0, hint)
		}
	}
	err := json.Unmarshal(raw, &d)
	if mode != 0 {
		if err != nil {
			d = syncObjectDescriptor{}
			err = json.Unmarshal(raw, &d)
		} else if len(d.Chunks) == 0 && cap(d.Chunks) > 0 {
			// [] gets a new empty slice and null gets nil in encoding/json.
			// Only a retained zero-length preallocation means omitted field.
			d.Chunks = nil
		}
	}
	return d, err
}

func lr182Object(n int, indent bool) []byte {
	d := syncObjectDescriptor{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: "a%?#", Metadata: map[string]string{"x": "unicode £ € \""}, Chunks: make([]syncChunkDescriptor, n)}
	for i := range d.Chunks {
		s := sha256.Sum256(fmt.Appendf(nil, "ZeroS3 LR182 fixture %d", i))
		d.Chunks[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(s[:]), Length: int64(1 + i%128000)}
		d.Size += d.Chunks[i].Length
	}
	var out []byte
	var e error
	if indent {
		out, e = json.MarshalIndent(d, "", "  ")
	} else {
		out, e = json.Marshal(d)
	}
	if e != nil {
		panic(e)
	}
	return out
}

func lr182Exact(t testing.TB, raw []byte) {
	t.Helper()
	want, base := lr182Decode(raw, 0)
	for mode := 1; mode <= 2; mode++ {
		got, e := lr182Decode(raw, mode)
		if fmt.Sprint(e) != fmt.Sprint(base) || !reflect.DeepEqual(got, want) {
			t.Fatal("different descriptor", mode, len(raw), len(got.Chunks), len(want.Chunks), e, base)
		}
	}
}
func TestLR182DescriptorExact(t *testing.T) {
	for _, n := range []int{0, 1, 63, 64, 128, 255, 256, 512, 4096, 16384, 32768, 50000} {
		for _, indent := range []bool{false, true} {
			raw := lr182Object(n, indent)
			lr182Exact(t, raw)
			for _, suffix := range []string{",\"chunks\":null}", ",\"chunks\":[]}", ",\"CHUNKS\":[null]}", ",\"chunks\":false}", ",\"chunks\":[{\"length\":-1}]}", ",\"chunks\":[{\"length\":9.5}]}", ",\"chunks\":[{\"sha256\":false}]}", ",\"chunks\":[{\"sha256\":\"unicode ƒ\"}]}"} {
				b := append(bytes.Clone(raw[:len(raw)-1]), suffix...)
				lr182Exact(t, b)
			}
			lr182Exact(t, raw[:len(raw)*3/4])
		}
	}
	for _, s := range []string{"null", "[]", "{}", "{\"chunks\":null}", "{\"chunks\":[]}", "{\"chunks\":null,\"ChUnKs\":[]}", "{\"metadata\":{\"v\":\"" + strings.Repeat("large field ", 4000) + "\"}}", "{\"unknown\":[" + strings.Repeat("{\"sha256\":\"outside chunks field\"},", 1600) + "null]}"} {
		lr182Exact(t, []byte(s))
	}
}

func FuzzLR182DescriptorParity(f *testing.F) {
	f.Add(lr182Object(256, false))
	f.Add(lr182Object(256, true))
	f.Add([]byte("{\"chunks\":[null]}"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) <= 256*1024 {
			lr182Exact(t, b)
		}
	})
}

var lr182Sink syncObjectDescriptor

func BenchmarkLR182Decode(b *testing.B) {
	for _, n := range []int{0, 128, 256, 4096, 16384, 32768} {
		for _, indent := range []bool{false, true} {
			if indent && n < 256 {
				continue
			}
			raw := lr182Object(n, indent)
			for _, arm := range []struct {
				name string
				mode int
			}{{"stock", 0}, {"counted", 1}, {"estimated", 2}, {"stock-repeat", 0}} {
				b.Run(fmt.Sprintf("%d/indent=%t/%s", n, indent, arm.name), func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(len(raw)))
					for range b.N {
						d, e := lr182Decode(raw, arm.mode)
						if e != nil || len(d.Chunks) != n {
							b.Fatal(e)
						}
						lr182Sink = d
					}
				})
			}
		}
	}
}
