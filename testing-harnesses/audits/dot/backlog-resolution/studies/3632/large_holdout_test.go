package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func init() { l44CompactNative3630 = proveNativeCompact3630 }

func proveNativeCompact3630(t *testing.T, target []byte, members []repMember, body, recipe []byte, data map[[32]byte][]byte) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("compact-translate"))
	_, e = s.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://compact-translate/body", Base64: target}}})
	must(e)
	_, sm, e := s.headServed("compact-translate", "body")
	must(e)
	b, e := s.newPackBuilder(tierHot, newCompressor(true), len(members)+1)
	must(e)
	defer b.Abort()
	seen := map[[32]byte]bool{}
	for _, m := range members {
		p, ok := data[m.SHA]
		if !ok || sha256.Sum256(p) != m.SHA {
			t.Fatal("member source")
		}
		if !seen[m.SHA] {
			b.Add(m.SHA, p)
			seen[m.SHA] = true
		}
	}
	id := sha256.Sum256(body)
	b.Add(id, body)
	path, entries, e := b.Finish()
	must(e)
	_, e = s.publishPack(tierHot, path, entries)
	must(e)
	targetID := sha256.Sum256(target)
	rec := &authRecord{SHA: targetID, Size: int64(len(target)), Gen: 1, Form: authFormRep, Root: &repRoot{ManifestUUID: sm.man.ManifestUUID, ObjSHA: targetID, ObjSize: int64(len(target)), Rep: id}}
	_, _, e = s.authProve(rec, 3)
	must(e)
	features, e := s.authRecordFeatures(rec)
	must(e)
	if !slices.Contains(features, deflateTranslateFeature) || !slices.Contains(features, deflateTranslateCompactFeature) || slices.Contains(features, deflateTranslateRelativeFeature) {
		t.Fatal("exact feature set", features)
	}
	must(s.authPublish(rec))
	if !slices.Contains(s.format.Features, deflateTranslateCompactFeature) || s.format.unknownFeature() != "" {
		t.Fatal("durable feature floor")
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	_, sm, e = s.headServed("compact-translate", "body")
	must(e)
	got, e := s.readServedRange(sm, 0, int64(len(target)))
	must(e)
	if !bytes.Equal(got, target) {
		t.Fatal("native whole after reopen")
	}
	for _, off := range []int{0, len(target) / 2, len(target) - 128} {
		got, e = s.readServedRange(sm, int64(off), int64(off+128))
		must(e)
		if !bytes.Equal(got, target[off:off+128]) {
			t.Fatal("native selected after reopen")
		}
	}
	check, e := s.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("native deep", check)
	}
	caps := s.AuthorityCaps()
	if !slices.Contains(caps.Features, deflateTranslateCompactFeature) {
		t.Fatal("native capability absent")
	}
	old := caps
	old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == deflateTranslateCompactFeature })
	var rejected bytes.Buffer
	e = s.ExportAuthorityClosureFor(targetID, old, nil, &rejected)
	if e == nil || rejected.Len() != 0 {
		t.Fatal("old capability accepted new native closure", e, rejected.Len())
	}
	var transport bytes.Buffer
	must(s.ExportAuthorityClosureFor(targetID, caps, nil, &transport))
	dst, e := OpenStore(t.TempDir())
	must(e)
	defer dst.Close()
	must(dst.CreateBucket("compact-translate"))
	_, e = dst.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://compact-translate/body", Base64: target}}})
	must(e)
	must(dst.ImportAuthorityClosure(bytes.NewReader(transport.Bytes())))
	lr, e := dst.authLoad(targetID)
	must(e)
	if lr == nil {
		t.Fatal("recipient authority missing")
	}
	_, _, e = dst.authProve(lr, 3)
	must(e)
	_, sm, e = dst.headServed("compact-translate", "body")
	must(e)
	got, e = dst.readServedRange(sm, 0, int64(len(target)))
	must(e)
	if !bytes.Equal(got, target) {
		t.Fatal("recipient exact body")
	}
	if !slices.Contains(dst.format.Features, deflateTranslateCompactFeature) {
		t.Fatal("recipient durable feature floor")
	}
	check, e = dst.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("recipient deep", check)
	}
	t.Logf("actual native compact authoritative body reopened, old peer refused, new peer exact transferred %d bytes", transport.Len())
}

func TestBacklogNativeCompactDetached3632(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	raw, e := os.ReadFile(filepath.Join(root, "net/http/server.go"))
	if e != nil {
		t.Fatal(e)
	}
	var inputs []detachedDeflateInput
	for i, stride := range []int{4096, 8192, 16384} {
		var buf bytes.Buffer
		w, e := gzip.NewWriterLevel(&buf, 6)
		if e != nil {
			t.Fatal(e)
		}
		w.Name = fmt.Sprintf("actual-http-%d", i)
		for off := 0; off < len(raw); off += stride {
			if _, e = w.Write(raw[off:min(len(raw), off+stride)]); e != nil {
				t.Fatal(e)
			}
			if off+stride < len(raw) {
				if e = w.Flush(); e != nil {
					t.Fatal(e)
				}
			}
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		wire := bytes.Clone(buf.Bytes())
		id := sha256.Sum256(wire)
		inputs = append(inputs, detachedDeflateInput{manifest: manifestV1{ObjectSHA256: fmt.Sprintf("%x", id), TotalLength: int64(len(wire)), ManifestUUID: fmt.Sprintf("actual-http-%d", i)}, wire: wire})
	}
	out, e := prepareDetachedDeflate(context.Background(), inputs)
	if e != nil || len(out) != len(inputs) {
		t.Fatal("actual detached compile", e, len(out))
	}
	for j, x := range out {
		body := x.records[x.root.Rep]
		rec, e := unmarshalRep(body, repProdLimits)
		if e != nil {
			t.Fatal(e)
		}
		p, e := parseDeflateTranslate(rec.Recipe)
		if e != nil {
			t.Fatal(e)
		}
		if p.mode != translateRelativeMode || rec.Recipe[4]&translateCompactBit != 0 {
			t.Fatal("previously admitted detached legacy wire changed")
		}
		b, _, e := p.read(0, len(inputs[j].wire), len(rec.Recipe), func(id [32]byte) ([]byte, error) {
			q, ok := x.records[id]
			if !ok || sha256.Sum256(q) != id {
				return nil, fmt.Errorf("member")
			}
			return q, nil
		})
		if e != nil || !bytes.Equal(b, inputs[j].wire) {
			t.Fatal("detached output", j, e)
		}
		t.Logf("actual detached HTTP archive %d frames=%d wire=%d exact", j, len(p.index.Frames), len(rec.Recipe))
	}
	// Broader actual detached geometry: source family with 1 MiB genuine
	// compiler data and independent gzip flush layouts, no synthetic token
	// tables. The ordinary planner decides whether a cohort is supported.
	paths, e := filepath.Glob(filepath.Join(root, "cmd/compile/internal/ssa/*.go"))
	if e != nil {
		t.Fatal(e)
	}
	var source []byte
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		source = append(source, b...)
		if len(source) >= 1<<20 {
			break
		}
	}
	if len(source) < 1<<20 {
		t.Fatal("actual compiler source")
	}
	source = source[:1<<20]
	for _, strides := range [][]int{{4096, 2048}, {1536, 1024}} {
		var wide []detachedDeflateInput
		for j, stride := range strides {
			var buf bytes.Buffer
			w, e := gzip.NewWriterLevel(&buf, 6)
			if e != nil {
				t.Fatal(e)
			}
			w.Name = fmt.Sprintf("actual-compiler-%d-%d", j, stride)
			for off := 0; off < len(source); off += stride {
				if _, e = w.Write(source[off:min(len(source), off+stride)]); e != nil {
					t.Fatal(e)
				}
				if off+stride < len(source) {
					if e = w.Flush(); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			wire := bytes.Clone(buf.Bytes())
			id := sha256.Sum256(wire)
			wide = append(wide, detachedDeflateInput{manifest: manifestV1{ObjectSHA256: fmt.Sprintf("%x", id), TotalLength: int64(len(wire)), ManifestUUID: fmt.Sprintf("actual-compiler-%d", stride)}, wire: wire})
		}
		candidates, e := prepareDetachedDeflate(context.Background(), wide)
		if e != nil {
			t.Logf("actual wide detached cohort %v held by existing planner: %v", strides, e)
			continue
		}
		if len(candidates) != len(wide) {
			t.Fatal("actual wide detached cohort count")
		}
		for j, c := range candidates {
			body := c.records[c.root.Rep]
			rec, e := unmarshalRep(body, repProdLimits)
			if e != nil {
				t.Fatal(e)
			}
			p, e := parseDeflateTranslate(rec.Recipe)
			if e != nil {
				t.Fatal(e)
			}
			b, _, e := p.read(0, len(wide[j].wire), len(rec.Recipe), func(id [32]byte) ([]byte, error) {
				q, ok := c.records[id]
				if !ok || sha256.Sum256(q) != id {
					return nil, fmt.Errorf("member")
				}
				return q, nil
			})
			if e != nil || !bytes.Equal(b, wide[j].wire) || p.mode != translateRelativeMode {
				t.Fatal("actual wide detached exact", j, e)
			}
			t.Logf("actual detached compiler stride=%d frames=%d recipe=%d complete=%d compact=%v exact", strides[j], len(p.index.Frames), len(rec.Recipe), len(body), rec.Recipe[4]&translateCompactBit != 0)
		}
	}
}
