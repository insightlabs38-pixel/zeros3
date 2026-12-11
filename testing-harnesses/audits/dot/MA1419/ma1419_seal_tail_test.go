package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"os"
	"testing"
)

func TestMA1419SealTailExact(t *testing.T) {
	for _, v1 := range []bool{true, false} {
		t.Run(fmt.Sprintf("v1=%t", v1), func(t *testing.T) {
			s, dir, want := df67SealStore(t, v1, 1400, 3500)
			s.segs.mu.Lock()
			seg := s.segs.active
			s.segs.mu.Unlock()
			if seg == nil || seg.v2 == v1 || len(seg.entries) < 1400 {
				t.Fatal("expected actual active segment")
			}
			body, e := os.ReadFile(seg.path)
			mustOK(t, e)
			if int64(len(body)) != seg.size {
				t.Fatal("fixture must be an exact durable segment")
			}
			rows := make([]byte, len(seg.entries)*packIndexEntrySize)
			for i, e := range seg.entries {
				putPackIndexEntry(rows[packIndexEntrySize*i:], e)
			}
			h := sha256.New()
			h.Write(body)
			h.Write(rows)
			var sum [32]byte
			h.Sum(sum[:0])
			var footer [packFooterSize]byte
			putPackFooterV(footer[:], uint64(len(seg.entries)), uint64(seg.size), sum, crc32.Checksum(rows, packCRC), seg.v2)
			s.sealSegments()
			files := packFiles(t, dir)
			if len(files) != 1 || len(segFiles(t, dir)) != 0 {
				t.Fatal("seal did not publish exact pack")
			}
			output, e := os.ReadFile(files[0])
			mustOK(t, e)
			boundary := len(body) + len(rows)
			if len(output) != boundary+len(footer) || !bytes.Equal(output[:len(body)], body) ||
				!bytes.Equal(output[len(body):boundary], rows) || !bytes.Equal(output[boundary:], footer[:]) {
				t.Fatal("physical header/body/index/footer identity changed")
			}
			if df67SealedPacks(t, dir) != 1 {
				t.Fatal("full verification")
			}
			mustOK(t, s.Close())
			r, e := OpenStore(dir)
			mustOK(t, e)
			defer r.Close()
			p1cCheck(t, r, want)
			p1cVerify(t, r)
		})
	}
}
