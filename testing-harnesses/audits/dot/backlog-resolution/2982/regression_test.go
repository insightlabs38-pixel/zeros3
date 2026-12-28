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
	"slices"
	"syscall"
	"testing"
)

func TestBacklogNativeTileZlib2982(t *testing.T) {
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
		if built == 0 {
			old := model.AuthorityCaps()
			old.Features = slices.DeleteFunc(old.Features, func(f string) bool { return f == tileZlibFeature })
			var frame bytes.Buffer
			if e = model.ExportAuthorityClosureFor(sha, old, nil, &frame); !errors.Is(e, errAuthTransferUnsupported) || frame.Len() != 0 {
				t.Fatal("old peer", e, frame.Len())
			}
			must(model.ExportAuthorityClosureFor(sha, model.AuthorityCaps(), nil, &frame))
			dst, e := OpenStore(t.TempDir())
			must(e)
			must(dst.ImportAuthorityClosure(bytes.NewReader(frame.Bytes())))
			if !slices.Contains(dst.formatSnapshot().Features, tileZlibFeature) {
				t.Fatal("import feature")
			}
			ac := dst.newAuthCtx()
			r, _, e := ac.body(sha, int64(len(body)), 1)
			must(e)
			out := make([]byte, len(body))
			n, e := r.ReadAt(out, 0)
			if n != len(out) || e != nil && e != io.EOF || !bytes.Equal(out, body) {
				t.Fatal("import exact")
			}
			ac.close()
			must(dst.Close())
		}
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
	for _, x := range items {
		check := func(s *Store, m manifestV1, lo, hi int64) {
			r := s.openObjectReader(m, byteRange{lo, hi})
			var out bytes.Buffer
			for {
				p, e := r.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			r.close()
			if !bytes.Equal(out.Bytes(), x.body[lo:hi+1]) {
				t.Fatal("native exact range", lo, hi)
			}
		}
		check(raw, x.raw, 0, int64(len(x.body))-1)
		check(model, x.model, 0, int64(len(x.body))-1)
		for _, p := range append(x.starts, 0, int64(len(x.body)-1)) {
			lo := max(0, p-2)
			hi := min(int64(len(x.body))-1, lo+4095)
			check(model, x.model, lo, hi)
		}
	}
	for _, s := range []*Store{raw, model} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	t.Logf("actual complete native tile family roots=%d fallback=%d raw packed=%d model packed=%d total=%d/%d", built, fallback, rp, mp, rw, mw)
}
