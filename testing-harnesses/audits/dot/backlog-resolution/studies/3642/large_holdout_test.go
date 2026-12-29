package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"slices"
	"testing"
)

func init() { compiledDescriptorNative3642 = qualifyCompiledDescriptor3642 }
func qualifyCompiledDescriptor3642(t *testing.T, target []byte, c *compiledAuthCandidate, body []byte) {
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
	rep, e := unmarshalRep(body, repProdLimits)
	must(e)
	compact := rep.Kind == repKindDeflateTranslate && rep.Recipe[4]&translateCompactBit != 0
	features, e := s.authRecordFeatures(rec)
	must(e)
	if slices.Contains(features, deflateTranslateCompactFeature) != compact {
		t.Fatal("exact compact feature support", features)
	}
	must(s.authPublish(rec))
	if compact && !slices.Contains(s.format.Features, deflateTranslateCompactFeature) {
		t.Fatal("durable compact descriptor floor")
	}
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
	caps := s.AuthorityCaps()
	if compact {
		old := caps
		old.Features = slices.DeleteFunc(slices.Clone(caps.Features), func(f string) bool { return f == deflateTranslateCompactFeature })
		var rejected bytes.Buffer
		if e := s.ExportAuthorityClosureFor(targetID, old, nil, &rejected); e == nil || rejected.Len() != 0 {
			t.Fatal("old compact capability unexpectedly accepted descriptor", e, rejected.Len())
		}
	}
	var wire bytes.Buffer
	must(s.ExportAuthorityClosureFor(targetID, caps, nil, &wire))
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
	t.Logf("actual automatic root=%d compact=%v physical header refs=%d exact native transfer=%d", len(body), compact, len(expected), wire.Len())
}
