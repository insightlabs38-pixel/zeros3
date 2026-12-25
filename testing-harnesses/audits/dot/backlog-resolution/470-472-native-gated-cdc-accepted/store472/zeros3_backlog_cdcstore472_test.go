package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogCDCStore472(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var bodies [][]byte
	bodies = append(bodies, bytes.Repeat([]byte{1, 9, 2, 10}, 1<<20))
	sparse := make([]byte, 4<<20)
	for i := 0; i < len(sparse); i += 16381 {
		for j := 0; j < 512 && i+j < len(sparse); j++ {
			sparse[i+j] = byte(i + j)
		}
	}
	bodies = append(bodies, sparse)
	for _, p := range []string{"wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt", "dex111-corpus/calendar-25.dex"} {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		bodies = append(bodies, b)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for j, b := range bodies {
		key := fmt.Sprintf("v/%d", j)
		var offsets []int
		var hashes [][32]byte
		for off := 0; off < len(b); {
			d := b[off:min(len(b), off+cdcMaxChunkSize)]
			n, _, _ := cdcCut458(d, 0, 0, 0)
			if n == 0 {
				n = len(d)
			}
			hashes = append(hashes, sha256.Sum256(d[:n]))
			off += n
			offsets = append(offsets, off)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(&backlog470FragmentReader{r: bytes.NewReader(b), steps: []int{17, 511, 4093, 16379}}, true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e != nil {
			done()
			t.Fatal(e)
		}
		if ing.objSHA256 != sha256.Sum256(b) || len(ing.chunks) != len(hashes) {
			done()
			t.Fatal("stored ingest plan", j)
		}
		off := 0
		for i, c := range ing.chunks {
			off += int(c.Length)
			if off != offsets[i] || c.SHA256 != fmt.Sprintf("%x", hashes[i]) {
				done()
				t.Fatal("native owner exact chunk", j, i)
			}
		}
		_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		done()
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("object=%d bytes=%d chunks=%d sha=%x", j, len(b), len(hashes), sha256.Sum256(b))
	}
	check := func() {
		for j, b := range bodies {
			key := fmt.Sprintf("v/%d", j)
			o441Check(t, s, key, b)
			obj, e := s.lookupObject("b", key)
			if e != nil {
				t.Fatal(e)
			}
			m, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			for _, size := range []int{4096, 65536} {
				start := (len(b) - size) / 2
				r := s.openBodyReaderFor(m, byteRange{int64(start), int64(start + size - 1)}, false)
				var out bytes.Buffer
				for {
					p, e := r.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						r.close()
						t.Fatal(e)
					}
					out.Write(p)
				}
				r.close()
				if !bytes.Equal(out.Bytes(), b[start:start+size]) {
					t.Fatal("exact native range", j, size)
				}
			}
		}
		o441Deep(t, s)
	}
	check()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	check()
}
