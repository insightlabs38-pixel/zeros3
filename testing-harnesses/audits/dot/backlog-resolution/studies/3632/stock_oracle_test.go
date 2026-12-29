package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"
)

func init() { legacyOversizeNative3631 = actualLegacyOversize3631 }
func actualLegacyOversize3631(t *testing.T, target []byte, members []repMember, body, recipe []byte, data map[[32]byte][]byte) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	s, e := OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("legacy-translate"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Transact(ctx, TransactionRequest{Version: 1, Do: []TransactionChange{{Put: "s3://legacy-translate/body", Base64: target}}}); e != nil {
		t.Fatal(e)
	}
	_, sm, e := s.headServed("legacy-translate", "body")
	if e != nil {
		t.Fatal(e)
	}
	targetID, repID := sha256.Sum256(target), sha256.Sum256(body)
	records := map[[32]byte][]byte{repID: body}
	for _, m := range members {
		p, ok := data[m.SHA]
		if !ok || sha256.Sum256(p) != m.SHA {
			t.Fatal("actual stored member")
		}
		records[m.SHA] = p
	}
	r := &repRoot{ManifestUUID: sm.man.ManifestUUID, ObjSHA: targetID, ObjSize: int64(len(target)), Rep: repID}
	c := &compiledAuthCandidate{kind: repKindDeflateTranslate, records: records, root: r}
	if e = s.stageCompiledAuthority(ctx, c, 0); e != nil {
		t.Logf("actual legacy complete=%d refused existing native staging: %v", len(body), e)
		return
	}
	if n, e := s.casStat(repID); e != nil || n != int64(len(body)) {
		t.Fatal("native staged root accounting", n, e)
	}
	rec := &authRecord{SHA: targetID, Size: int64(len(target)), Gen: 1, Form: authFormRep, Root: r}
	if _, _, e = s.authProve(rec, 3); e != nil {
		t.Logf("actual legacy complete=%d refused existing native proof: %v", len(body), e)
		return
	}
	if e = s.authPublish(rec); e != nil {
		t.Logf("actual legacy complete=%d refused existing native authority: %v", len(body), e)
		return
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(root)
	if e != nil {
		t.Fatal(e)
	}
	_, sm, e = s.headServed("legacy-translate", "body")
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.readServedRange(sm, 0, int64(len(target)))
	if e != nil || !bytes.Equal(got, target) {
		t.Fatal("legacy local reopened exact", e)
	}
	for _, off := range []int{0, len(target) / 2, len(target) - 128} {
		got, e := s.readServedRange(sm, int64(off), int64(off+128))
		if e != nil || !bytes.Equal(got, target[off:off+128]) {
			t.Fatal("legacy local range", e)
		}
	}
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal("legacy local deep", e, check)
	}
	var wire bytes.Buffer
	e = s.ExportAuthorityClosureFor(targetID, s.AuthorityCaps(), nil, &wire)
	t.Logf("actual legacy local authoritative loose complete=%d verified reopened/deep; native transfer bytes=%d error=%v", len(body), wire.Len(), e)
	if e != nil && wire.Len() != 0 {
		t.Fatal("partial native transfer", e)
	}
}
