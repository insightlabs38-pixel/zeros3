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

func TestBacklogZip64Wire1582(t *testing.T) {
	mode, work := os.Getenv("ZEROS3_1582_ARM"), os.Getenv("ZEROS3_1582_WORK")
	if work == "" {
		t.Fatal("fixture root required")
	}
	for _, fixture := range []struct{ name, path string }{{"mixed", filepath.Join(os.Getenv("ZEROS3_1573_FIXTURES"), "forced-small-wide.zip")}, {"wide-count", filepath.Join(os.Getenv("ZEROS3_1567_FIXTURES"), "count-65536.zip")}} {
		raw, e := os.ReadFile(fixture.path)
		if e != nil {
			t.Fatal(e)
		}
		dir := filepath.Join(work, fixture.name)
		wire := filepath.Join(work, fixture.name+".root")
		if mode == "write" {
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
				t.Fatal(e)
			}
			_, m, e := s.HeadObject("b", "original")
			if e != nil {
				t.Fatal(e)
			}
			canon := &repCanon{}
			root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
			if e != nil || canon.File == nil {
				t.Fatal("actual new root", e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
			if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
				e = fmt.Errorf("canonical identity")
			}
			if e == nil {
				_, e = s.commitIngested("b", "canonical", ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			p, e := root.marshal()
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(wire, p, 0600); e != nil {
				t.Fatal(e)
			}
			t.Logf("zip1582 candidate wrote fixture=%s root_id=%x wire_sha256=%x original=%d canonical=%d", fixture.name, root.Rep, sha256.Sum256(p), len(raw), canon.Size)
			canon.close()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			continue
		}
		if mode != "read" {
			t.Fatal("invalid arm")
		}
		p, e := os.ReadFile(wire)
		if e != nil {
			t.Fatal(e)
		}
		root, e := unmarshalRepRoot(p)
		if e != nil {
			t.Fatal("old native root wire validation", e)
		}
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal("old native store open", e)
		}
		_, cm, e := s.HeadObject("b", "canonical")
		if e != nil {
			t.Fatal(e)
		}
		wantBody, e := decodeHexSHA256(cm.ObjectSHA256)
		if e != nil {
			t.Fatal(e)
		}
		src := s.newRepSource(root.Descs, nil)
		body := s.newAuthObjAt(cm)
		env := &repEnv{Src: src, Limits: repProdLimits, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != wantBody || size != cm.TotalLength {
				return nil, fmt.Errorf("wrong exact canonical identity")
			}
			return body, nil
		}}
		c, e := env.open(root.Rep)
		if e != nil || c.Rep.Kind != repKindZip {
			t.Fatal("old native decoder", e)
		}
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("old exact original ZIP64 reconstruction", e)
		}
		for _, off := range []int64{0, int64(len(raw)) / 3, int64(len(raw)) - 4096} {
			c, e = env.open(root.Rep)
			if e != nil {
				t.Fatal(e)
			}
			var b bytes.Buffer
			if e = zipReadRange(c, off, 4096, &b); e != nil || !bytes.Equal(b.Bytes(), raw[off:off+4096]) {
				t.Fatal("old exact ZIP64 range", off, e)
			}
		}
		src.close()
		body.close()
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("old native deep", e, v.Issues)
		}
		t.Logf("zip1582 stock read fixture=%s root_id=%x wire_sha256=%x exact_original=%x ranges=3", fixture.name, root.Rep, sha256.Sum256(p), sum)
		s.Close()
	}
}
