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

func init() { compiledDescriptorNative3634 = qualifyCompiledDescriptor3634 }
func qualifyCompiledDescriptor3634(t *testing.T, target []byte, c *compiledAuthCandidate, body []byte) {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// The same exact actual candidate must charge every physical root ref,
	// in logical read order, never the absent oversized logical CAS digest.
	g := &rgGraph{cid: map[[32]byte]int32{}}
	for id := range c.records {
		g.cid[id] = int32(len(g.cid))
	}
	o := &rgOpt{}
	must(g.layoutCompiled(o, c.root, c.frames))
	var expected []int32
	if d := c.root.Descs[c.root.Rep]; d != nil {
		for _, r := range d.Refs {
			expected = append(expected, g.cid[r.SHA])
		}
	} else {
		expected = []int32{g.cid[c.root.Rep]}
	}
	if !slices.Equal(o.hdr, expected) || len(o.units) != len(c.frames) {
		t.Fatal("compiled physical header model", o.hdr, expected)
	}
	if len(body) <= repDirectMax {
		t.Logf("actual direct compiled layout exact: %d bytes and %d header refs", len(body), len(expected))
		return
	}
	ctx := context.Background()
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("compiled-desc"))
	_, e = s.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://compiled-desc/body", Base64: target}}})
	must(e)
	_, sm, e := s.headServed("compiled-desc", "body")
	must(e)
	c.root.ManifestUUID = sm.man.ManifestUUID
	must(s.stageCompiledAuthority(ctx, c, 0))
	targetID := sha256.Sum256(target)
	rec := &authRecord{SHA: targetID, Size: int64(len(target)), Gen: 1, Form: authFormRep, Root: c.root}
	_, _, e = s.authProve(rec, 3)
	must(e)
	must(s.authPublish(rec))
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	_, sm, e = s.headServed("compiled-desc", "body")
	must(e)
	got, e := s.readServedRange(sm, 0, int64(len(target)))
	must(e)
	if !bytes.Equal(got, target) {
		t.Fatal("descriptor source native whole")
	}
	for _, off := range []int{0, len(target) / 2, len(target) - 128} {
		got, e = s.readServedRange(sm, int64(off), int64(off+128))
		must(e)
		if !bytes.Equal(got, target[off:off+128]) {
			t.Fatal("descriptor source native selected")
		}
	}
	check, e := s.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("descriptor source deep", check)
	}
	if len(body) <= repDirectMax+1024 {
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "compiled-desc", Workers: 1, AllowRep: true, Candidates: 2, MaxBases: 1, MinObject: 4096}, Profile: "archive", Algorithm: "local", CompiledTransforms: true}
		rep, e := s.AuthorityOptimize(ctx, pol)
		must(e)
		if rep.Options == 0 {
			t.Fatal("kept descriptor planner not exercised")
		}
		t.Logf("actual kept descriptor optimizer options=%d planned=%d", rep.Options, rep.Planned.Bytes)
	}
	var wire bytes.Buffer
	must(s.ExportAuthorityClosureFor(targetID, s.AuthorityCaps(), nil, &wire))
	dst, e := OpenStore(t.TempDir())
	must(e)
	defer dst.Close()
	must(dst.CreateBucket("compiled-desc"))
	_, e = dst.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://compiled-desc/body", Base64: target}}})
	must(e)
	must(dst.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dr, e := dst.authLoad(targetID)
	must(e)
	if dr == nil || dr.Root.Rep != c.root.Rep || dr.Root.Descs[dr.Root.Rep] == nil {
		t.Fatal("recipient original logical root")
	}
	_, _, e = dst.authProve(dr, 3)
	must(e)
	_, sm, e = dst.headServed("compiled-desc", "body")
	must(e)
	got, e = dst.readServedRange(sm, 0, int64(len(target)))
	must(e)
	if !bytes.Equal(got, target) {
		t.Fatal("descriptor recipient exact")
	}
	check, e = dst.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("descriptor recipient deep", check)
	}
	t.Logf("actual automatic root=%d physical header refs=%d exact native transfer=%d", len(body), len(expected), wire.Len())
}
func TestBacklogNativeCompiledBitPatch3634(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src", "net/http/server.go"))
	if e != nil {
		t.Fatal(e)
	}
	gz := func(name string) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Name = name
		if _, e = w.Write(raw); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		return b.Bytes()
	}
	base, target := gz("actual-base"), gz("actual-target")
	bm := manifestV1{ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(base)), TotalLength: int64(len(base)), ManifestUUID: "actual-base"}
	for off := 0; off < len(base); off += 32768 {
		p := base[off:min(len(base), off+32768)]
		bm.Chunks = append(bm.Chunks, chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256(p)), Length: int64(len(p))})
	}
	tm := manifestV1{ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(target)), TotalLength: int64(len(target)), ManifestUUID: "actual-target"}
	c, e := prepareCompiledAuthority(context.Background(), bm, tm, base, target, "bitpatch")
	if e != nil {
		t.Fatal(e)
	}
	if c.kind != repKindBitPatch || c.root.Descs[c.root.Rep] != nil {
		t.Fatal("small existing bitpatch root changed")
	}
	body := c.records[c.root.Rep]
	if sha256.Sum256(body) != c.root.Rep {
		t.Fatal("bitpatch root commitment")
	}
	qualifyCompiledDescriptor3634(t, target, c, body)
}
