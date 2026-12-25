package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNSPageCodec977(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_977_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 8192
	key := func(i int) string { return fmt.Sprintf("family/%04d/item/%06d", i/128, i) }
	body := func(i, epoch int) []byte {
		off := (i%512*353 + epoch*7919) % (len(raw) - 128)
		if os.Getenv("ZEROS3_977_UNIQUE") != "" || (os.Getenv("ZEROS3_977_MIXED") != "" && i%2 == 0) {
			return append(bytes.Clone(raw[off:off+128]), []byte(fmt.Sprintf("/%d/%d", i, epoch))...)
		}
		return raw[off : off+128]
	}
	for ep := 0; ep < 3; ep++ {
		for j := 0; j < keys; j++ {
			i := j
			if os.Getenv("ZEROS3_977_MIXED") != "" {
				i = (j * 7919) % keys
			}
			if ep > 0 && i%8 != ep {
				continue
			}
			b := body(i, ep)
			d := s.beginOp()
			ing, err := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
			if err == nil {
				_, err = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
			}
			d()
			if err != nil {
				t.Fatal(err)
			}
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native deep", e, vr.Issues)
	}
	s.mu.Lock()
	g := s.ns.gen
	g.acquire()
	s.mu.Unlock()
	defer g.release()
	measureNSPageCodec977(t, g)
}
