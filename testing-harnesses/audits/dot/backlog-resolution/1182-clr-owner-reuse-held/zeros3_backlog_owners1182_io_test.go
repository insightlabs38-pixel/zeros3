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

type ownersIO1182 struct {
	*readOwner1182
	at, calls int64
}

func (r *ownersIO1182) ReadAt(b []byte, off int64) (int, error) {
	r.calls++
	if r.calls == r.at {
		return 0, io.ErrUnexpectedEOF
	}
	return r.readOwner1182.ReadAt(b, off)
}
func TestBacklogOwners1182IO(t *testing.T) {
	files, e := filepath.Glob(filepath.Join(os.Getenv("ZEROS3_BACKLOG_1182_ROOT"), "*.dll"))
	if e != nil || len(files) != 5 {
		t.Fatal(e)
	}
	for _, p := range files {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		f, e := repCLParse(bytes.NewReader(raw), int64(len(raw)), repCLLimits{})
		if e != nil {
			t.Fatal(e)
		}
		r := &readOwner1182{Reader: bytes.NewReader(raw), h: sha256.New()}
		c := &repCLCtx{F: f, source: &repCLclrSource{r: r, size: int64(len(raw)), lo: -1}}
		if e = buildOwnersStock1182(c); e != nil || c.err != nil {
			t.Fatal(e, c.err)
		}
		for _, at := range []int64{1, max(1, r.calls/2), r.calls} {
			a := &ownersIO1182{readOwner1182: &readOwner1182{Reader: bytes.NewReader(raw), h: sha256.New()}, at: at}
			b := &ownersIO1182{readOwner1182: &readOwner1182{Reader: bytes.NewReader(raw), h: sha256.New()}, at: at}
			c0 := &repCLCtx{F: f, source: &repCLclrSource{r: a, size: int64(len(raw)), lo: -1}}
			c1 := &repCLCtx{F: f, source: &repCLclrSource{r: b, size: int64(len(raw)), lo: -1}}
			e0, e1 := buildOwnersStock1182(c0), c1.BuildOwners()
			if fmt.Sprint(e0) != fmt.Sprint(e1) || fmt.Sprint(c0.err) != fmt.Sprint(c1.err) || !ownerEqual1182(c0, c1) || a.calls != b.calls || !bytes.Equal(a.h.Sum(nil), b.h.Sum(nil)) {
				t.Fatal("ordinary ReaderAt error receipt differs", filepath.Base(p), at, e0, e1, c0.err, c1.err)
			}
			if e0 == nil && c0.err == nil {
				t.Fatal("ordinary I/O error did not reach caller", at)
			}
		}
	}
}
