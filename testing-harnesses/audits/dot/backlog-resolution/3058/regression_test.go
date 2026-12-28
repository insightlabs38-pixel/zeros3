package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeTileDBRawFrameHistory3058(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		File    string
		WireSHA string `json:"wire_sha"`
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3055/out/result.json")
	must(e)
	must(json.Unmarshal(p, &rows))
	mk := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("family")); return s }
	raw, model := mk(), mk()
	defer raw.Close()
	defer model.Close()
	put := func(s *Store, key string, b []byte) manifestV1 {
		v, e := s.PutObject("family", key, b, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
		must(e)
		return m
	}
	type span struct{ a, z int }
	type item struct {
		Body       []byte
		Raw, Model manifestV1
		Frames     []span
	}
	var items []item
	for i, q := range rows {
		body, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metahistory3055/__meta", q.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(body)) != q.WireSHA {
			t.Fatal("source identity")
		}
		a, m := put(raw, fmt.Sprint(i), body), put(model, fmt.Sprint(i), body)
		ps := int(binary.LittleEndian.Uint32(body[30:]))
		pos := 42 + ps
		count := binary.LittleEndian.Uint64(body[34+ps:])
		spans := []span{{0, pos}}
		var frames []span
		for j := uint64(0); j < count; j++ {
			start := pos
			orig, wire, meta := int(binary.LittleEndian.Uint32(body[pos:])), int(binary.LittleEndian.Uint32(body[pos+4:])), int(binary.LittleEndian.Uint32(body[pos+8:]))
			pos += 12
			g := body[pos : pos+meta]
			pos += meta
			spans = append(spans, span{start, pos})
			if binary.LittleEndian.Uint32(g) != 0 || binary.LittleEndian.Uint32(g[4:]) != 1 || int(binary.LittleEndian.Uint32(g[8:])) != orig || int(binary.LittleEndian.Uint32(g[12:])) != wire {
				t.Fatal("actual frame scope")
			}
			z, e := zlib.NewReader(bytes.NewReader(body[pos : pos+wire]))
			must(e)
			n, e := io.Copy(io.Discard, z)
			must(e)
			must(z.Close())
			if n != int64(orig) {
				t.Fatal("actual decoded extent")
			}
			f := span{pos, pos + wire}
			spans = append(spans, f)
			frames = append(frames, f)
			pos += wire
		}
		if pos != len(body) || count != 7 {
			t.Fatal("actual complete span extent")
		}
		model.repEnsure()
		b := model.newRepBuilder(m.TotalLength, model.repDescLookup, nil)
		b.depth = 1
		rep := &repObject{Kind: repKindConcat, Size: int64(len(body))}
		model.rep.catMu.RLock()
		for _, v := range spans {
			if v.z <= v.a {
				t.Fatal("zero span")
			}
			n := int64(v.z - v.a)
			must(b.budget.entries(1))
			must(b.budget.inspect(n))
			id, e := b.putStream(io.NewSectionReader(bytes.NewReader(body), int64(v.a), n), n)
			must(e)
			rep.Members = append(rep.Members, repMember{Role: repStored, SHA: id, Size: n})
		}
		model.rep.catMu.RUnlock()
		id, e := b.finishRep(rep)
		must(e)
		must(b.flush())
		sum := sha256.Sum256(body)
		must(b.proof(id, int64(len(body)), sum))
		reach, e := b.env.reachable(id)
		must(e)
		root := &repRoot{ManifestUUID: m.ManifestUUID, ObjSHA: sum, ObjSize: m.TotalLength, Rep: id, Descs: map[[32]byte]*repDesc{}}
		for _, object := range reach.Order {
			if d := b.src.desc(object); d != nil {
				root.Descs[object] = d
			}
		}
		floor, e := repFloorOf(b.env, reach)
		must(e)
		must(model.publishRepRootAt(root, floor))
		b.close()
		rec := &authRecord{SHA: sum, Size: int64(len(body)), Gen: 1, Form: authFormRep, Root: root}
		_, _, e = model.authProve(rec, 4)
		must(e)
		must(model.authPublish(rec))
		items = append(items, item{body, a, m, frames})
	}
	measure := func(s *Store) (pack, whole int64) {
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
		return
	}
	rp, rw := measure(raw)
	mp, mw := measure(model)
	t.Logf("actual natural raw frame native pack=%d/%d store=%d/%d", rp, mp, rw, mw)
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
			if !bytes.Equal(out.Bytes(), x.Body[lo:hi+1]) {
				t.Fatal("exact raw natural frame", i, lo, hi)
			}
		}
		for _, j := range []int{0, len(x.Frames) / 2, len(x.Frames) - 1, -1} {
			lo, hi := int64(0), int64(len(x.Body)-1)
			if j >= 0 {
				lo = int64(x.Frames[j].a)
				hi = min(int64(len(x.Body)-1), lo+4095)
			}
			read(raw, x.Raw, lo, hi)
			read(model, x.Model, lo, hi)
			for _, a := range []bool{false, true, true, false} {
				runtime.GC()
				c, w := cpu(), time.Now()
				for k := 0; k < 8; k++ {
					if a {
						read(model, x.Model, lo, hi)
					} else {
						read(raw, x.Raw, lo, hi)
					}
				}
				t.Logf("paired source=%d frame=%d model=%t bytes=%d samples=8 cpu_ns=%d wall_ns=%d", i, j, a, hi-lo+1, cpu()-c, time.Since(w).Nanoseconds())
			}
		}
	}
	for _, s := range []*Store{raw, model} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
}
