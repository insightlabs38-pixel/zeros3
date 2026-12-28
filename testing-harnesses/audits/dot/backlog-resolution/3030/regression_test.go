package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeTileZlibParentABBA3030(t *testing.T) {
	t.Setenv("ZEROS3_EXPERIMENTAL_TILE_ZLIB", "1")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Path, File string
		Wire       int64
	}
	var a struct{ Tiles []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &a))
	var scale []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2939/out/result.json")
	must(e)
	must(json.Unmarshal(b, &scale))
	var paths []string
	for _, v := range a.Tiles {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path))
	}
	for _, v := range scale {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File))
	}
	mk := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("family")); return s }
	raw, model := mk(), mk()
	defer raw.Close()
	defer model.Close()
	put := func(s *Store, key string, b []byte) manifestV1 {
		n, e := s.PutObject("family", key, b, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		return m
	}
	type item struct {
		body       []byte
		raw, model manifestV1
		starts     []int64
	}
	items := []item{}
	built, fallback := 0, 0
	for i, p := range paths {
		body, e := os.ReadFile(p)
		must(e)
		a, m := put(raw, fmt.Sprint(i), body), put(model, fmt.Sprint(i), body)
		if i == 0 {
			overlay := map[[32]byte][]byte{}
			r, _, e := model.repConstructMem(m, nil, nil, 0, false, overlay)
			must(e)
			if r == nil || slices.Contains(model.formatSnapshot().Features, tileZlibFeature) {
				t.Fatal("dry planning mutated capability")
			}
		}
		it := item{body: body, raw: a, model: m}
		e = model.repBuild(m)
		if errors.Is(e, errRepUnsupported) {
			fallback++
			items = append(items, it)
			continue
		}
		must(e)
		root, e := model.loadRepRoot(m.ManifestUUID)
		must(e)
		if !slices.Contains(model.formatSnapshot().Features, tileZlibFeature) {
			t.Fatal("missing root feature")
		}
		need, e := model.repRootReplay(root)
		must(e)
		if !need.tileZlib {
			t.Fatal("closure feature")
		}
		src := model.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		rep, e := env.loadRep(root.Rep)
		must(e)
		if rep.Kind != repKindConcat {
			t.Fatal("outer concat kind")
		}
		var pos, derived int64
		for _, member := range rep.Members {
			if member.Role == repDerived {
				child, e := env.loadRep(member.Child)
				must(e)
				if child.Kind != repKindTileZlib {
					t.Fatal("zlib child kind")
				}
				it.starts = append(it.starts, pos)
				derived += member.Size
			}
			pos += member.Size
		}
		n, h, e := env.reconstruct(root.Rep, io.Discard)
		must(e)
		src.close()
		if n != int64(len(body)) || h != sha256.Sum256(body) || pos != n || len(it.starts) == 0 {
			t.Fatal("exact tile graph")
		}
		sha := sha256.Sum256(body)
		rec := &authRecord{SHA: sha, Size: int64(len(body)), Gen: 1, Form: authFormRep, Root: root}
		feats, e := model.authRecordFeatures(rec)
		must(e)
		if !slices.Contains(feats, tileZlibFeature) {
			t.Fatal("authority feature")
		}
		_, _, e = model.authProve(rec, 4)
		must(e)
		must(model.authPublish(rec))

		built++
		items = append(items, it)
		t.Logf("actual tile=%s derived=%d/%d zlib children=%d", filepath.Base(p), derived, len(body), len(it.starts))
	}
	if built < 3 {
		t.Fatal("insufficient real tile roots", built, fallback)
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
	t.Logf("actual packed raw=%d graph=%d whole=%d/%d roots=%d fallback=%d", rp, mp, rw, mw, built, fallback)
	cpu := func() int64 {
		var r syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
		return r.Utime.Nano() + r.Stime.Nano()
	}
	for i, x := range items {
		if len(x.starts) == 0 {
			continue
		}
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
				t.Fatal("native exact range")
			}
		}
		type query struct {
			label  string
			lo, hi int64
		}
		var queries []query
		for _, j := range []int{0, len(x.starts) / 2, len(x.starts) - 1} {
			p := x.starts[j]
			queries = append(queries, query{fmt.Sprintf("child%d", j), p, min(int64(len(x.body))-1, p+4095)})
		}
		queries = append(queries, query{"whole", 0, int64(len(x.body)) - 1})
		for _, q := range queries {
			read(raw, x.raw, q.lo, q.hi)
			read(model, x.model, q.lo, q.hi)
			for rep := 0; rep < 2; rep++ {
				order := []bool{false, true, true, false}
				if rep%2 == 1 {
					order = []bool{true, false, false, true}
				}
				for _, graph := range order {
					runtime.GC()
					before := cpu()
					wall := time.Now()
					const iterations = 4
					for k := 0; k < iterations; k++ {
						if graph {
							read(model, x.model, q.lo, q.hi)
						} else {
							read(raw, x.raw, q.lo, q.hi)
						}
					}
					t.Logf("paired source=%d query=%s bytes=%d graph=%t rep=%d samples=%d cpu_ns=%d wall_ns=%d", i, q.label, q.hi-q.lo+1, graph, rep, iterations, cpu()-before, time.Since(wall).Nanoseconds())
				}
			}
		}
	}
}
