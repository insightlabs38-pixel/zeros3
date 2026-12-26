package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestBacklogProtectedBatchTar1683(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	const size = 64 << 10
	type target struct {
		key  string
		want []byte
		rc   protBodyReceipt
	}
	var objects []target
	for i := 0; i < 48; i++ {
		k := fmt.Sprintf("object-%02d", i)
		body := source[i*size : (i+1)*size]
		_, e = s.PutObject("reference", k, body, "", nil)
		ok(e)
		objects = append(objects, target{key: k, want: body})
		if i%2 == 1 {
			s.sealSegments()
		}
	}
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Uncovered != 0 {
		t.Fatalf("native protected generation %+v", rep)
	}
	for i := range objects {
		objects[i].rc, e = protectIssueBodyReceipt(context.Background(), s, "reference", objects[i].key)
		ok(e)
	}
	// Pick actual native single-pack targets grouped by the physical hint
	// rather than assuming seal pairs became particular packs.
	groups := map[string][]target{}
	for _, obj := range objects {
		ids := map[string]bool{}
		for _, id := range obj.rc.Hints {
			ids[id] = true
		}
		if len(ids) != 1 || len(obj.rc.SegmentHints) != 0 {
			continue
		}
		for id := range ids {
			groups[id] = append(groups[id], obj)
		}
	}
	var picked []target
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		if len(groups[id]) >= 2 {
			picked = append(picked, groups[id][0], groups[id][1])
		}
		if len(picked) >= 16 {
			break
		}
	}
	if len(picked) < 8 {
		t.Fatal("actual paired single-pack targets too few", len(picked))
	}
	t.Logf("batch1683 true same-pack selected=%d bodies=%d actual_packs=%d", len(picked), len(objects), len(groups))
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	for _, nd := range []int{3, 2} {
		for _, shared := range []bool{false, true, true, false} {
			p, _, e := protRestorePlaces(domains[:nd], picked[0].rc.Set)
			ok(e)
			var src *mendSource
			var rd *protBodyReader
			union := map[string]string{}
			for _, o := range picked {
				for h, id := range o.rc.Hints {
					union[h] = id
				}
			}
			opened := map[*protReader]bool{}
			var metadata, data int64
			var packOpen, decoded int
			finish := func() {
				for _, l := range rd.cache {
					opened[l.r] = true
				}
				for _, v := range src.r.open {
					metadata += v.read
					decoded += v.missed
				}
				rd.close()
				src.r.close()
			}
			start := time.Now()
			if shared {
				src, e = openMendSource(p)
				ok(e)
				rd, e = newProtBodyReader(context.Background(), p, src, union, nil, false)
				ok(e)
			}
			var archive bytes.Buffer
			tw := tar.NewWriter(&archive)
			for _, o := range picked {
				if !shared {
					src, e = openMendSource(p)
					ok(e)
					rd, e = newProtBodyReader(context.Background(), p, src, o.rc.Hints, nil, false)
					ok(e)
				}
				if !o.rc.matches(src.g) {
					t.Fatal("single cut")
				}
				ok(tw.WriteHeader(&tar.Header{Name: o.key, Mode: 0600, Size: int64(len(o.want)), Typeflag: tar.TypeReg, ModTime: time.Unix(0, 0)}))
				ok(rd.write(o.rc, tw))
				for _, l := range rd.cache {
					opened[l.r] = true
				}
				if !shared {
					finish()
				}
			}
			if shared {
				finish()
			}
			ok(tw.Close())
			// The actual fixture proves any one body opens at most one data pack,
			// so every reader is seen in the cache after its object, even if later
			// evicted. Closed readers retain their exact helper counters.
			for v := range opened {
				packOpen++
				data += v.read
				decoded += v.missed
			}
			p.close()
			tr := tar.NewReader(bytes.NewReader(archive.Bytes()))
			for _, o := range picked {
				h, e := tr.Next()
				ok(e)
				if h.Name != o.key || h.Size != int64(len(o.want)) {
					t.Fatal("archive entry identity")
				}
				b, e := io.ReadAll(tr)
				ok(e)
				if sha256.Sum256(b) != sha256.Sum256(o.want) {
					t.Fatal("archive actual body proof")
				}
			}
			if _, e = tr.Next(); e != io.EOF {
				t.Fatal("archive extra data", e)
			}
			t.Logf("batch1683 domains=%d shared=%v objects=%d tar_bytes=%d data_helper=%d metadata_helper=%d data_pack_opens=%d reconstructed=%d elapsed_ms=%.3f", nd, shared, len(picked), archive.Len(), data, metadata, packOpen, decoded, float64(time.Since(start).Microseconds())/1000)
		}
	}
}
