package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeCOGDeclaredBlockSharing3072(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type file struct {
		File    string
		WireSHA string `json:"wire_sha"`
		IFDs    []struct {
			Tiles []struct {
				ByteRange [2]int64 `json:"byte_range"`
				Present   *bool
			}
		}
	}
	var rows []file
	for _, n := range []string{"3065", "3068"} {
		p, e := os.ReadFile("/tmp/zs-resume/studies/" + n + "/out/result.json")
		must(e)
		var all []file
		must(json.Unmarshal(p, &all))
		for _, x := range all {
			if x.File == "tiled-deflate.tif" || x.File == "cog-deflate.tif" || x.File == "sparse-deflate.tif" {
				rows = append(rows, x)
			}
		}
	}
	if len(rows) != 3 {
		t.Fatal("source panel")
	}
	mk := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("family")); return s }
	raw, aligned := mk(), mk()
	defer raw.Close()
	defer aligned.Close()
	type item struct {
		body         []byte
		raw, aligned manifestV1
		starts       []int64
	}
	var items []item
	for i, x := range rows {
		body, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-cog3062", x.File))
		must(e)
		sum := sha256.Sum256(body)
		if fmt.Sprintf("%x", sum) != x.WireSHA {
			t.Fatal("exact source")
		}
		key := fmt.Sprint(i)
		a, e := raw.PutObject("family", key, body, "application/octet-stream", nil)
		must(e)
		rm, e := raw.readVerifiedManifest(a.manifestUUID, a.manifestSHA256)
		must(e)
		var rd composeReader
		var pos int64
		add := func(end int64) {
			if end > pos {
				rd.pieces = append(rd.pieces, composePiece{at: pos, n: end - pos})
				pos = end
			}
		}
		var spans [][2]int64
		for _, d := range x.IFDs {
			for _, z := range d.Tiles {
				if z.Present != nil && !*z.Present {
					continue
				}
				spans = append(spans, z.ByteRange)
			}
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i][0] < spans[j][0] })
		var starts []int64
		for _, z := range spans {
			if z[0] < pos || z[1] <= z[0] || z[1] > int64(len(body)) {
				t.Fatal("actual physical tile extent")
			}
			add(z[0])
			starts = append(starts, z[0])
			add(z[1])
		}
		add(int64(len(body)))

		func() {
			must(aligned.HeadBucket("family"))
			defer aligned.beginOp()()
			n := int64(len(body))
			hold, e := aligned.admitBudget(t.Context(), "family", key, n, "", 0, false)
			must(e)
			defer hold.release()
			release, e := aligned.ingestSlots.acquireFor(t.Context(), aligned.slotOwner("family", key))
			must(e)
			defer release()
			adm, e := aligned.space.admit(aligned.root, 0)
			must(e)
			defer adm.release()
			expect := &xdBaseRef{SHA: sum, Size: n}
			ing, e := aligned.ingestStream(hold.wrap(bytes.NewReader(body), n), true, ingestOptions{size: n, expected: expect, cuts: rd.cut, overlapFlush: true})
			must(e)
			ing.budget = hold
			if ing.size != n || ing.objSHA256 != sum {
				ing.finishIngest()
				t.Fatal("complete source proof")
			}
			_, e = aligned.commitIngested("family", key, ing, "application/octet-stream", nil, putCondition{})
			must(e)
		}()
		_, am, e := aligned.HeadObject("family", key)
		must(e)
		items = append(items, item{body, rm, am, starts})
	}
	measure := func(s *Store) (pack, whole, logical int64, unique int) {
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := d.Info()
				if e != nil {
					return e
				}
				n := v.Sys().(*syscall.Stat_t).Blocks * 512
				whole += n
				if filepath.Ext(p) == ".pack" {
					pack += n
				}
			}
			return nil
		}))
		m := map[[32]byte]int64{}
		for i := range items {
			_, x, e := s.HeadObject("family", fmt.Sprint(i))
			must(e)
			p, e := chunkPieces(x)
			must(e)
			for _, c := range p {
				m[c.SHA] = c.Len
			}
		}
		for _, n := range m {
			logical += n
		}
		return pack, whole, logical, len(m)
	}
	rp, rw, rl, rc := measure(raw)
	ap, aw, al, ac := measure(aligned)
	t.Logf("actual ordinary declared TIFF block packed=%d/%d whole=%d/%d unique logical=%d/%d chunks=%d/%d", rp, ap, rw, aw, rl, al, rc, ac)
	cpu := func() int64 {
		var r syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
		return r.Utime.Nano() + r.Stime.Nano()
	}
	for i, x := range items {
		read := func(s *Store, m manifestV1, lo, hi int64) {
			r := s.openObjectReader(m, byteRange{lo, hi})
			defer r.close()
			var out bytes.Buffer
			for {
				p, e := r.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			if !bytes.Equal(out.Bytes(), x.body[lo:hi+1]) {
				t.Fatal("exact aligned TIFF object", i, lo, hi)
			}
		}
		for _, j := range []int{0, len(x.starts) / 2, len(x.starts) - 1, -1} {
			lo, hi := int64(0), int64(len(x.body)-1)
			if j >= 0 {
				lo = x.starts[j]
				hi = min(int64(len(x.body)-1), lo+4095)
			}
			read(raw, x.raw, lo, hi)
			read(aligned, x.aligned, lo, hi)
			for _, a := range []bool{false, true, true, false} {
				runtime.GC()
				c, w := cpu(), time.Now()
				for k := 0; k < 8; k++ {
					if a {
						read(aligned, x.aligned, lo, hi)
					} else {
						read(raw, x.raw, lo, hi)
					}
				}
				t.Logf("paired source=%d frame=%d declared=%t bytes=%d samples=8 cpu_ns=%d wall_ns=%d", i, j, a, hi-lo+1, cpu()-c, time.Since(w).Nanoseconds())
			}
		}
	}
	for _, s := range []*Store{raw, aligned} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
}
