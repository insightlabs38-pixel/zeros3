package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeTileDBHighEntropyFallback3103(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
        Timestamp int `json:"timestamp"`
		File    string
		WireSHA string `json:"wire_sha"`
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3090/out/result.json")
	must(e)
	must(json.Unmarshal(p, &rows))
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
		paths, e := filepath.Glob(fmt.Sprintf("/workspace/scratch/59970b1bf780/zs-tiledb-largehistory3090/__meta/__%d_%d_*", x.Timestamp, x.Timestamp))
		must(e)
		if len(paths) != 1 {
			t.Fatal("actual large revision source")
		}
		body, e := os.ReadFile(paths[0])
		must(e)
		sum := sha256.Sum256(body)
		if fmt.Sprintf("%x", sum) != x.WireSHA {
			t.Fatal("exact source")
		}
		key := fmt.Sprint(i)
		a, e := aligned.PutObject("family", key, body, "application/octet-stream", nil)
		must(e)
		am, e := aligned.readVerifiedManifest(a.manifestUUID, a.manifestSHA256)
		must(e)
		var rd composeReader
		var pos int64
		add := func(end int64) {
			if end > pos {
				rd.pieces = append(rd.pieces, composePiece{at: pos, n: end - pos})
				pos = end
			}
		}
		ps := int(binary.LittleEndian.Uint32(body[30:]))
		at := 42 + ps
		count := binary.LittleEndian.Uint64(body[34+ps:])
		add(int64(at))
		var starts []int64
		for j := uint64(0); j < count; j++ {
			n, w, m := int(binary.LittleEndian.Uint32(body[at:])), int(binary.LittleEndian.Uint32(body[at+4:])), int(binary.LittleEndian.Uint32(body[at+8:]))
			at += 12
			meta := body[at : at+m]
			at += m
			if len(meta) != 16 || binary.LittleEndian.Uint32(meta) != 0 || binary.LittleEndian.Uint32(meta[4:]) != 1 || int(binary.LittleEndian.Uint32(meta[8:])) != n || int(binary.LittleEndian.Uint32(meta[12:])) != w {
				t.Fatal("actual producer span")
			}
			add(int64(at))
			starts = append(starts, int64(at))
			at += w
			add(int64(at))
		}
		if at != len(body) || count < 2 {
			t.Fatal("exact geometry")
		}
		func() {
			must(raw.HeadBucket("family"))
			defer raw.beginOp()()
			n := int64(len(body))
			hold, e := raw.admitBudget(t.Context(), "family", key, n, "", 0, false)
			must(e)
			defer hold.release()
			release, e := raw.ingestSlots.acquireFor(t.Context(), raw.slotOwner("family", key))
			must(e)
			defer release()
			adm, e := raw.space.admit(raw.root, 0)
			must(e)
			defer adm.release()
			expect := &xdBaseRef{SHA: sum, Size: n}
			ing, e := raw.ingestStream(hold.wrap(bytes.NewReader(body), n), true, ingestOptions{size: n, expected: expect, cuts: func(int64) int64 { return math.MaxInt64 }, overlapFlush: true})
			must(e)
			ing.budget = hold
			if ing.size != n || ing.objSHA256 != sum {
				ing.finishIngest()
				t.Fatal("complete source proof")
			}
			_, e = raw.commitIngested("family", key, ing, "application/octet-stream", nil, putCondition{})
			must(e)
		}()
		_, rm, e := raw.HeadObject("family", key)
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
 if rl!=al||rc!=ac{t.Fatal("high entropy ordinary fallback changed chunks",rl,al,rc,ac)}
	t.Logf("actual large history ordinary stock/auto packed=%d/%d whole=%d/%d unique logical=%d/%d chunks=%d/%d", rp, ap, rw, aw, rl, al, rc, ac)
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
				t.Fatal("exact aligned object", i, lo, hi)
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
				for k := 0; k < 4; k++ {
					if a {
						read(aligned, x.aligned, lo, hi)
					} else {
						read(raw, x.raw, lo, hi)
					}
				}
				t.Logf("paired source=%d frame=%d declared=%t bytes=%d samples=4 cpu_ns=%d wall_ns=%d", i, j, a, hi-lo+1, cpu()-c, time.Since(w).Nanoseconds())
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
