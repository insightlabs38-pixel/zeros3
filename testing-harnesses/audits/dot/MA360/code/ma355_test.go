package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func ma355Fixture(t testing.TB, n int) []byte {
	t.Helper()
	if n == 0 {
		var side struct {
			ReadIndexBytes  int    `json:"read_index_bytes"`
			ReadIndexSHA256 string `json:"read_index_sha256"`
		}
		p := os.Getenv("MA355_NATIVE_SIDECAR")
		if p == "" {
			t.Skip("set MA355_NATIVE_SIDECAR")
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, &side); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(strings.TrimSuffix(p, ".remote") + ".pack")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		b = make([]byte, side.ReadIndexBytes)
		if _, err = f.ReadAt(b, packHeaderSize); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != side.ReadIndexSHA256 {
			t.Fatal("fixture digest")
		}
		return b
	}
	b := make([]byte, 16+16*n, 16+16*n+n*64)
	copy(b, "ZSRI")
	b[4], b[5] = 1, 14
	binary.LittleEndian.PutUint32(b[8:12], uint32(n))
	for i := 0; i < n; i++ {
		r := b[16+16*i:][:16]
		binary.LittleEndian.PutUint64(r, uint64(i*8192+16))
		r[8] = byte(i % 3)
		sz := (i % 9) * 11
		binary.LittleEndian.PutUint32(r[12:16], uint32(sz))
		for j := 0; j < sz; j++ {
			b = append(b, byte(i+j))
		}
	}
	return b
}
func ma355Probe(b []byte, i int) uint64 { return binary.LittleEndian.Uint64(b[16+16*i:]) }
func TestMA355WirePoint(t *testing.T) {
	for _, n := range []int{1, 257, 65536, 0} {
		b := ma355Fixture(t, n)
		ri, err := parseRemoteReadIndex(b)
		if err != nil {
			t.Fatal(err)
		}
		n = int(binary.LittleEndian.Uint32(b[8:12]))
		at := 16 + 16*n
		for i := 0; i < n; i++ {
			r := b[16+16*i:][:16]
			off := ma355Probe(b, i)
			sz := int(binary.LittleEndian.Uint32(r[12:]))
			e, ok := ri.find(off)
			if !ok || e.off != off || e.kind != r[8] || cap(e.data) != sz || !bytes.Equal(e.data, b[at:at+sz]) {
				t.Fatal(i, e, ok)
			}
			if _, ok = ri.find(off + 1); ok {
				t.Fatal("false positive", i)
			}
			at += sz
		}
		if _, ok := ri.find(0); ok {
			t.Fatal("pre-first false positive")
		}
		for _, k := range []int{0, 4, 5, 6, 15, 16 + 9, 16 + 14} {
			c := bytes.Clone(b)
			c[k] = 255
			if _, err := parseRemoteReadIndex(c); err == nil {
				t.Fatal("accepted invalid fixture at", k)
			}
		}
	}
}

var ma355RI *remoteReadIndex
var ma355Entry remoteReadEntry

func BenchmarkMA355Index(b *testing.B) {
	for _, shape := range []struct {
		name string
		n    int
	}{{"native", 0}, {"many", 65536}, {"middle", 4096}} {
		data := ma355Fixture(b, shape.n)
		n := int(binary.LittleEndian.Uint32(data[8:12]))
		b.Run(shape.name+"/open", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var err error
				ma355RI, err = parseRemoteReadIndex(data)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
		ri, err := parseRemoteReadIndex(data)
		if err != nil {
			b.Fatal(err)
		}
		r := rand.New(rand.NewSource(122))
		queries := make([]uint64, 4096)
		for i := range queries {
			queries[i] = ma355Probe(data, r.Intn(n)) + uint64(i&1)
		}
		b.Run(shape.name+"/mixed-probe", func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				ma355Entry, _ = ri.find(queries[i&4095])
				i++
			}
		})
	}
}
