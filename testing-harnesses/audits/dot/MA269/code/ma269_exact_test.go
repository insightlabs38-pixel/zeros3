package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

var sm269 *servedManifest

func scanCanonicalChunksStock269(data []byte) (pre, post, sums []byte, ends []int64, ok bool) {
	if bytes.HasPrefix(data, []byte(manifestBinMagic)) {
		return
	}
	k := bytes.Index(data, servedChunksKey)
	if k < 0 {
		return
	}
	// A second "chunks" member (any shape) would override this list in encoding/json.
	if bytes.Count(data, servedChunksName) != 1 {
		return
	}
	pre = data[:k+len(servedChunksKey)-1] // ... "chunks":
	p := k + len(servedChunksKey)
	if p >= len(data) {
		return
	}
	// Records are at least ~100 bytes; pre-size from the remaining length.
	est := (len(data) - p) / 100
	sums, ends = make([]byte, 0, 32*est), make([]int64, 0, est)
	var total int64
	if data[p] == ']' {
		return pre, data[p+1:], sums, ends, true
	}
	for {
		if !bytes.HasPrefix(data[p:], servedRecHead) {
			return
		}
		p += len(servedRecHead)
		if p+64 > len(data) {
			return
		}
		var d [32]byte
		for i := 0; i < 32; i++ {
			hi, lo := servedHexVal[data[p+2*i]], servedHexVal[data[p+2*i+1]]
			if hi|lo == 0xff || hi > 15 || lo > 15 {
				return
			}
			d[i] = hi<<4 | lo
		}
		p += 64
		if !bytes.HasPrefix(data[p:], servedRecMid) {
			return
		}
		p += len(servedRecMid)
		start := p
		var n int64
		for p < len(data) && data[p] >= '0' && data[p] <= '9' {
			if p-start >= 18 {
				return
			}
			n = n*10 + int64(data[p]-'0')
			p++
		}
		if p == start || (data[start] == '0' && p-start > 1) || p >= len(data) || data[p] != '}' {
			return
		}
		p++
		if total > math.MaxInt64-n {
			return
		}
		total += n
		sums, ends = append(sums, d[:]...), append(ends, total)
		if p >= len(data) {
			return
		}
		switch data[p] {
		case ',':
			p++
		case ']':
			return pre, data[p+1:], sums, ends, true
		default:
			return
		}
	}
}

func parse269(data []byte, id string, h [32]byte, mode int) (*servedManifest, error) {
	if mode == 1 || mode == 2 {
		return parseServedManifest(data, id, h)
	}
	if pre, post, sum, ends, ok := scanCanonicalChunksStock269(data); ok {
		spliced := make([]byte, 0, len(pre)+2+len(post))
		spliced = append(append(append(spliced, pre...), '[', ']'), post...)
		var m manifestV1
		if e := json.Unmarshal(spliced, &m); e != nil {
			return nil, fmt.Errorf("manifest %s is corrupt: %w", id, e)
		}
		if len(m.Chunks) == 0 {
			m.Chunks = nil
			z := &servedManifest{man: m, sha: h, sums: sum, ends: ends}
			return z, z.check()
		}
	}
	return parseServedManifest(data, id, h)
}
func TestMA269JSONTailCapacity(t *testing.T) {
	for _, n := range []int{0, 16, 512, 16384} {
		for _, width := range []int{100, 64 << 10, 256 << 10} {
			r := make([]chunkRef, n)
			for i := range r {
				r[i] = chunkRef{fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(i)))), 1 + int64(i)%16384}
			}
			var total int64
			for _, k := range r {
				total += k.Length
			}
			m := buildManifestV1FromRefs(r, total, sha256.Sum256([]byte("test")), "0123456789abcdef0123456789abcdef", "application/octet-stream", map[string]string{"tail": strings.Repeat("te[]z", width/5)})
			m.ManifestUUID = "00000000-0000-7000-8000-000000000269"
			m.VersionID = "00000000-0000-7000-8000-000000000268"
			b, e := json.Marshal(m)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.Sum256(b)
			orig, e := parseServedManifest(b, m.ManifestUUID, h)
			if e != nil {
				t.Fatal(e)
			}
			for _, a := range []int{1, 2} {
				z, e := parse269(b, m.ManifestUUID, h, a)
				if e != nil || !reflect.DeepEqual(z.man, orig.man) || !bytes.Equal(z.sums, orig.sums) || !reflect.DeepEqual(z.ends, orig.ends) {
					t.Fatal(n, width, a, e)
				}
			}
			count := 32
			if n >= 16384 {
				count = 8
			}
			for rep := range 7 {
				for j := range 4 {
					a := (rep + j) % 4
					runtime.GC()
					var h0, h1 runtime.MemStats
					runtime.ReadMemStats(&h0)
					start := time.Now()
					for range count {
						sm269, e = parse269(b, m.ManifestUUID, h, a)
						if e != nil {
							t.Fatal(e)
						}
					}
					ms := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&h1)
					fmt.Printf("MA269 %d %d %d %d %d %d %d %d\n", n, width, rep, a, count, cap(sm269.sums)+8*cap(sm269.ends), h1.TotalAlloc-h0.TotalAlloc, ms)
				}
			}
		}
	}
}
