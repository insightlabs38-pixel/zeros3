package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestMA68LiveBodyFootprint(t *testing.T) {
	s := ma68Store(t, 8<<10)
	ma68OK(t, s.CreateBucket("b"))
	const count = 720
	objects := make([][]byte, count)
	for i := range count {
		name := fmt.Sprintf("live/%04d", i)
		var body []byte
		for k := range 6 {
			h := ma68SHA(10000 + i*10 + k)
			body = append(body, h[:]...)
		}
		objects[i] = body
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		ma68OK(t, e)
		_, e = s.commitIngested("b", name, ing, "application/octet-stream", nil, putCondition{})
		ma68OK(t, e)
		_, m, e := s.HeadObject("b", name)
		ma68OK(t, e)
		if len(m.Chunks) != 1 {
			t.Fatal("expected a single live chunk")
		}
		ch, e := decodeHexSHA256(m.Chunks[0].SHA256)
		ma68OK(t, e)
		k, e := decodeHexSHA256(m.ObjectSHA256)
		ma68OK(t, e)
		r := &authRecord{SHA: k, Gen: 1, Size: m.TotalLength, Form: authFormPin, Pieces: []authPiece{{SHA: ch, Len: m.Chunks[0].Length}}}
		raw, e := r.marshal()
		ma68OK(t, e)
		s.auth.pubMu.Lock()
		e = s.authWriteGrouped(r, raw, false)
		s.auth.pubMu.Unlock()
		ma68OK(t, e)
	}
	check := func(stage string, s *Store) {
		t.Helper()
		for i := 0; i < count; i += 7 {
			_, m, e := s.HeadObject("b", fmt.Sprintf("live/%04d", i))
			ma68OK(t, e)
			r, e := s.authOpenReader(m, byteRange{0, m.TotalLength - 1})
			ma68OK(t, e)
			if r == nil {
				t.Fatal("test did not hit grouped authority")
			}
			var out []byte
			for {
				b, e := r.next()
				if e == io.EOF {
					break
				}
				ma68OK(t, e)
				out = append(out, b...)
			}
			r.close()
			if !bytes.Equal(out, objects[i]) {
				t.Fatalf("%s: live object %d differed", stage, i)
			}
		}
		rep, e := s.Verify(true)
		if e != nil || !rep.OK() {
			t.Fatalf("%s verify: %v %+v", stage, e, rep.Issues)
		}
	}
	check("pre", s)
	for loop := range 2 {
		logical, physical := ma68GroupFootprint(t, s)
		rep, e := s.agCompact(false)
		ma68OK(t, e)
		newL, newP := ma68GroupFootprint(t, s)
		t.Logf("live object_count=%d pass=%d logical=%d/%d physical=%d/%d bytes_copied=%d groups_rewritten=%d", count, loop, logical, newL, physical, newP, rep.BytesCopied, rep.Compacted)
		if os.Getenv("MA68_EXPECT_DENSE") == "1" && (rep.Compacted != 0 || newP != physical || newL != logical) {
			t.Fatal("unnecessary write to fully live groups")
		}
	}
	v, e := OpenStoreShared(s.root)
	ma68OK(t, e)
	defer v.Close()
	check("reopen", v)
}
