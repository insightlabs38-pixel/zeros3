package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func zarrGeometry1938(in *composeInput, off, n int64) ([32]byte, error) {
	var z [32]byte
	ext, e := in.rows(off, n)
	if e != nil {
		return z, e
	}
	h := sha256.New()
	var b [24]byte
	// Same relative physical extent commitment regardless of container coordinates.
	// Full semantic identity also needs codec/dtype/shape, fixed by this panel.
	for _, x := range ext {
		var sum [32]byte
		switch x.flags {
		case ftChunk, ftChunkOp:
			sum = x.sum
		case ftInline:
			sum = sha256.Sum256(x.data)
		default:
			return z, fmt.Errorf("unusable extent kind")
		}
		binary.LittleEndian.PutUint64(b[:], uint64(x.start()-off))
		binary.LittleEndian.PutUint64(b[8:], uint64(x.off))
		binary.LittleEndian.PutUint64(b[16:], uint64(x.n))
		h.Write(b[:])
		h.Write(sum[:])
	}
	h.Sum(z[:0])
	return z, nil
}
func TestBacklogReferenceZarrAlignedFacts1938(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/tmp/zs-resume/studies/1937/data"
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	put := func(key string, b []byte) {
		_, e := s.PutObject("data", key, b, "application/octet-stream", nil)
		ok(e)
	}
	open := func(key string) *composeInput {
		ob, man, e := s.HeadObject("data", key)
		ok(e)
		return s.composeManifest(ob.manifestUUID, ob.manifestSHA256, man.TotalLength)
	}
	verifyRange := func(in *composeInput, off, n int64, want []byte) {
		r := in.open(off, n)
		b, e := io.ReadAll(r)
		r.Close()
		ok(e)
		if !bytes.Equal(b, want) {
			t.Fatal("exact native stored range")
		}
	}
	var compared, rawMatches, alignedMatches, absent int
	var inputBytes, reused int64
	for shard := 0; shard < 32; shard++ {
		p := filepath.Join(root, "t5-shard-edit", "c", fmt.Sprint(shard), "0")
		body, e := os.ReadFile(p)
		if os.IsNotExist(e) {
			continue
		}
		ok(e)
		if len(body) < 68 {
			t.Fatal("index")
		}
		wire := body[len(body)-68 : len(body)-4]
		if crc32.Checksum(wire, crc32.MakeTable(crc32.Castagnoli)) != binary.LittleEndian.Uint32(body[len(body)-4:]) {
			t.Fatal("actual index CRC")
		}
		type inner struct {
			off, n   int64
			index    int
			original []byte
		}
		var rows []inner
		for j := 0; j < 4; j++ {
			off, n := binary.LittleEndian.Uint64(wire[j*16:]), binary.LittleEndian.Uint64(wire[j*16+8:])
			global := 4*shard + j
			if global >= 126 {
				if off != ^uint64(0) || n != ^uint64(0) {
					t.Fatal("padded missing")
				}
				continue
			}
			raw, e := os.ReadFile(filepath.Join(root, "t5-zstd-edit", "c", fmt.Sprint(global), "0"))
			if off == ^uint64(0) && n == ^uint64(0) {
				if !os.IsNotExist(e) {
					t.Fatal("missing source equality")
				}
				absent++
				continue
			}
			ok(e)
			if off > uint64(len(body)-68) || n > uint64(len(body)-68)-off || n == 0 || !bytes.Equal(raw, body[off:off+n]) {
				t.Fatal("actual encoded inner bytes")
			}
			rows = append(rows, inner{int64(off), int64(n), global, raw})
		}
		rawKey, alignedKey := fmt.Sprintf("raw-%d", shard), fmt.Sprintf("aligned-%d", shard)
		put(rawKey, body)
		sort.Slice(rows, func(i, j int) bool { return rows[i].off < rows[j].off })
		var ranges []ComposeRange
		at := int64(0)
		zero := 0
		add := func(off, n int64) {
			if n > 0 {
				size := n
				ranges = append(ranges, ComposeRange{Source: &zero, Offset: off, Length: &size})
			}
		}
		for _, v := range rows {
			if v.off < at {
				t.Fatal("overlapping actual index")
			}
			add(at, v.off-at)
			add(v.off, v.n)
			at = v.off + v.n
		}
		add(at, int64(len(body))-at)
		want := fmt.Sprintf("%x", sha256.Sum256(body))
		res, e := s.Compose(t.Context(), ComposeRequest{Version: 2, Bucket: "data", Key: alignedKey, Sources: []ComposeSource{{Bucket: "data", Key: rawKey}}, Ranges: ranges, CutAtRanges: true, SHA256: want})
		ok(e)
		if res.Size != int64(len(body)) || res.SHA256 != want {
			t.Fatal("compose identity")
		}
		reused += res.Reused
		inputBytes += res.Size
		rawIn, alignedIn := open(rawKey), open(alignedKey)
		verifyRange(alignedIn, 0, res.Size, body)
		for _, v := range rows {
			k := fmt.Sprintf("single-%d", v.index)
			put(k, v.original)
			single := open(k)
			verifyRange(single, 0, v.n, v.original)
			verifyRange(rawIn, v.off, v.n, v.original)
			verifyRange(alignedIn, v.off, v.n, v.original)
			a, e := zarrGeometry1938(single, 0, v.n)
			ok(e)
			b, e := zarrGeometry1938(rawIn, v.off, v.n)
			ok(e)
			c, e := zarrGeometry1938(alignedIn, v.off, v.n)
			ok(e)
			compared++
			if a == b {
				rawMatches++
			}
			if a == c {
				alignedMatches++
			}
		}
	}
	if compared+absent != 126 || absent != 1 {
		t.Fatalf("actual chunk roster %d %d", compared, absent)
	}
	t.Logf("actual represented chunks=%d missing=%d native same geometry raw=%d aligned=%d exact native whole shard bytes=%d reused=%d", compared, absent, rawMatches, alignedMatches, inputBytes, reused)
	// Entire native store after actual object and compose publication.
	q, e := s.Verify(true)
	ok(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
}
