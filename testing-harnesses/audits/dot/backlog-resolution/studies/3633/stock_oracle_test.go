package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"slices"
	"testing"
)

func init() { compiledDescriptorTest3633 = actualCompiledDescriptor3633 }
func actualCompiledDescriptor3633(t *testing.T, target []byte, members []repMember, body, recipe []byte, data map[[32]byte][]byte) {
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
	must(s.CreateBucket("compiled-desc"))
	_, e = s.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://compiled-desc/body", Base64: target}}})
	must(e)
	_, sm, e := s.headServed("compiled-desc", "body")
	must(e)
	targetID, repID := sha256.Sum256(target), sha256.Sum256(body)
	records := map[[32]byte][]byte{}
	for _, m := range members {
		p, ok := data[m.SHA]
		if !ok || sha256.Sum256(p) != m.SHA {
			t.Fatal("actual member")
		}
		records[m.SHA] = p
	}
	// Exact same production CDC chunker and descriptor validation used by
	// repBuilder.putStream, but retain the source logical root commitment.
	desc := &repDesc{Size: int64(len(body))}
	cdc := newCDCChunker(bytes.NewReader(body))
	defer cdc.release()
	var reconstructed []byte
	for {
		p, e := cdc.nextView()
		if e == io.EOF {
			break
		}
		must(e)
		id := sha256.Sum256(p)
		records[id] = bytes.Clone(p)
		desc.Refs = append(desc.Refs, repChunkRef{SHA: id, Len: uint32(len(p))})
		reconstructed = append(reconstructed, p...)
	}
	must(desc.validate())
	if !bytes.Equal(reconstructed, body) || sha256.Sum256(reconstructed) != repID {
		t.Fatal("descriptor logical binding")
	}
	if _, ok := records[repID]; ok {
		t.Fatal("oversize logical root staged as loose record")
	}
	for _, p := range records {
		if len(p) > repDirectMax {
			t.Fatal("non-packable physical record")
		}
	}
	r := &repRoot{ManifestUUID: sm.man.ManifestUUID, ObjSHA: targetID, ObjSize: int64(len(target)), Rep: repID, Descs: map[[32]byte]*repDesc{repID: desc}}
	c := &compiledAuthCandidate{kind: repKindDeflateTranslate, records: records, root: r}
	must(s.stageCompiledAuthority(ctx, c, 0))
	rec := &authRecord{SHA: targetID, Size: int64(len(target)), Gen: 1, Form: authFormRep, Root: r}
	refs, e := s.authRecordChunks(rec)
	must(e)
	for _, x := range refs {
		if x.Length > maxSyncChunkBytes {
			t.Fatal("descriptor closure has oversized physical chunk", x)
		}
	}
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
		t.Fatal("native descriptor whole reopened")
	}
	for _, off := range []int{0, len(target) / 2, len(target) - 128} {
		got, e = s.readServedRange(sm, int64(off), int64(off+128))
		must(e)
		if !bytes.Equal(got, target[off:off+128]) {
			t.Fatal("descriptor selected")
		}
	}
	check, e := s.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("descriptor deep", check)
	}
	caps := s.AuthorityCaps()
	features, e := s.authRecordFeatures(rec)
	must(e)
	if !slices.Contains(features, deflateTranslateFeature) {
		t.Fatal("old feature absent")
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
	if dr == nil || dr.Root.Rep != repID || dr.Root.Descs[repID] == nil {
		t.Fatal("recipient descriptor identity")
	}
	_, _, e = dst.authProve(dr, 3)
	must(e)
	_, sm, e = dst.headServed("compiled-desc", "body")
	must(e)
	got, e = dst.readServedRange(sm, 0, int64(len(target)))
	must(e)
	if !bytes.Equal(got, target) {
		t.Fatal("recipient descriptor body")
	}
	check, e = dst.Verify(true)
	must(e)
	if !check.OK() {
		t.Fatal("recipient descriptor deep", check)
	}
	t.Logf("actual legacy logical recipe=%d root=%d physical refs=%d closure=%d exact native transferred=%d", len(recipe), len(body), len(desc.Refs), len(refs), wire.Len())
}
