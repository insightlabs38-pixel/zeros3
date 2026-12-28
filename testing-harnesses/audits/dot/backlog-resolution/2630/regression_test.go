package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"syscall"
	"testing"
	"time"
)

func physical2630(root string) (int64, error) {
	var total int64
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			fi, e := d.Info()
			if e != nil {
				return e
			}
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				total += st.Blocks * 512
			}
		}
		return nil
	})
	return total, e
}
func TestBacklogSelectiveCodedLiteral2630(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	cur, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	packRoot := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3790/tmp"
	gp0, e := os.ReadFile(filepath.Join(packRoot, "default.pack"))
	must(e)
	gp1, e := os.ReadFile(filepath.Join(packRoot, "full.pack"))
	must(e)
	if string(gp0[:4]) != "PACK" || string(gp1[:4]) != "PACK" {
		t.Fatal("actual Git pack artifact")
	}
	if fmtHash2630(gp0) != "47a61ab639ed97de05cbb0e6df8f74c2e540ed192970113ba4129387953e294e" || fmtHash2630(gp1) != "f10186bbc270095188bcaaf6ff6c6b4ec4f66d38ec12c3ca067b90f8c8a22498" {
		t.Fatal("actual prior Git producer receipt")
	}
	base := cur[:4<<20]
	edit := bytes.Clone(base)
	for j := 0; j < 6; j++ {
		copy(edit[(j+1)*500000:(j+1)*500000+131072], gp1[j*196608:j*196608+131072])
	}
	shifted := bytes.Clone(gp0)
	for j := 0; j < 4; j++ {
		copy(shifted[(j+1)*250000:(j+1)*250000+65536], gp1[(j+1)*500000:(j+1)*500000+65536])
	}
	small0, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3820/tmp", "input-blobs.pack"))
	must(e)
	small1, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma3820/tmp", "full.pack"))
	must(e)
	cases := []struct {
		name         string
		base, target []byte
	}{{"larger-same-revisions-Git", gp0, gp1}, {"compressed-pack-edit", base, edit}, {"actual-pack-edit", gp0, shifted}, {"small-actual-Git", small0, small1}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bs, ts := sha256.Sum256(c.base), sha256.Sum256(c.target)
			if bs == ts {
				t.Skip("identical fixture")
			}
			t.Logf("actual base=%x target=%x lengths=%d/%d", bs, ts, len(c.base), len(c.target))
			idx, e := dwDcoreBuildIndex([][]byte{c.base}, dwDcoreDefaultParams())
			must(e)
			ops := xdFromDw(idx.Match(c.target))
			opts := xdEncOpts{span: 128 << 10, program: 128 << 10, coding: true, resid: true, demote: true}
			srcs := []xdSrc{{sha: bs, data: c.base}}
			for _, arm := range []string{"stock", "selective-isolation"} {
				start := time.Now()
				var blob []byte
				var refs []xdBaseRef
				blob, refs, e = xdEncodeOpsPol(srcs, ops, c.target, ts, opts)
				must(e)
				blob, e = xdRecodeFrames(blob, srcs, xdCoders{static: true}, 0, 0)
				must(e)
				changed := 0
				if arm != "stock" {
					original := bytes.Clone(blob)
					blob, changed, e = selectedCodedIsolation2630(blob, srcs, c.target)
					must(e)
					if changed == 0 && !bytes.Equal(original, blob) {
						t.Fatal("held source changed")
					}
				}
				t.Logf("case=%s arm=%s selected coded frames=%d", c.name, arm, changed)

				encTime := time.Since(start)
				if len(refs) == 0 {
					t.Logf("case=%s arm=%s no native base references, held non-delta control envelope=%d", c.name, arm, len(blob))
					continue
				}

				hdr, more, e := xdParseHeader(blob)
				must(e)
				if more || hdr.total != int64(len(blob)) {
					t.Fatal("envelope")
				}
				rawFrames, codedFrames := 0, 0
				for _, f := range hdr.frames {
					if f.mode == 0 {
						rawFrames++
					} else {
						codedFrames++
					}
				}
				dir := filepath.Join(t.TempDir(), "store")
				s, e := OpenStore(dir)
				must(e)
				must(s.CreateBucket("fixture"))
				_, e = s.PutObject("fixture", "base", c.base, "", nil)
				must(e)
				_, e = s.PutObject("fixture", "target", c.target, "", nil)
				must(e)
				_, baseMan, e := s.HeadObject("fixture", "base")
				must(e)
				must(s.authEnsurePin(&authObj{sha: bs, man: baseMan, bucket: "fixture", key: "base"}))
				before, e := physical2630(dir)
				must(e)
				pieces, e := s.authWritePieces(t.Context(), blob)
				must(e)
				rec := &authRecord{SHA: ts, Size: int64(len(c.target)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: pieces}
				_, _, e = s.authProve(rec, 4)
				must(e)
				must(s.authPublish(rec))
				after, e := physical2630(dir)
				must(e)
				_, body, e := s.GetObject("fixture", "target")
				must(e)
				if !bytes.Equal(body, c.target) {
					t.Fatal("whole native authority")
				}
				must(s.Close())
				s, e = OpenStore(dir)
				must(e)
				var offsets []int
				for j := 0; j < 12; j++ {
					offsets = append(offsets, j*(len(c.target)-4096)/11)
				}
				if c.name == "compressed-pack-edit" {
					for j := 0; j < 6; j++ {
						offsets = append(offsets, (j+1)*500000+65536)
					}
				} else if c.name == "actual-pack-edit" {
					for j := 0; j < 4; j++ {
						offsets = append(offsets, (j+1)*250000+32768)
					}
				}
				var fetched, program int64
				for _, off := range offsets {
					ctx := s.newAuthCtx()
					ctx.cc = nil
					b, r, e := ctx.body(ts, int64(len(c.target)), 0)
					must(e)
					if r == nil || r.Form != authFormDelta {
						t.Fatal("native authority not open")
					}
					data := make([]byte, 4096)
					n, e := b.ReadAt(data, int64(off))
					if e != nil && e != io.EOF {
						t.Fatal(e)
					}
					if n != len(data) || !bytes.Equal(data, c.target[off:off+len(data)]) {
						t.Fatal("exact selected range")
					}
					fetched += ctx.st.pieceBytes.Load()
					program += ctx.st.progBytes.Load()
					ctx.close()
				}
				verdict, e := s.Verify(true)
				must(e)
				if !verdict.OK() {
					t.Fatal(verdict.Issues)
				}
				must(s.AuthorityRevert(ts))
				_, body, e = s.GetObject("fixture", "target")
				must(e)
				if !bytes.Equal(body, c.target) {
					t.Fatal("revert")
				}
				must(s.Close())
				t.Logf("case=%s arm=%s native envelope=%d pieces=%d raw/coded frames=%d/%d source allocation delta=%d exact cold ranges=%d logical piece bytes=%d program bytes=%d encode=%s", c.name, arm, len(blob), len(pieces), rawFrames, codedFrames, after-before, len(offsets), fetched, program, encTime)
			}
		})
	}
}

func fmtHash2630(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
