package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type bf16290Resolver struct {
	id  ncNumcoreID
	raw []byte
	lay *ncNumcoreLayout
}

func (r bf16290Resolver) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	if id != r.id {
		return ncNumcoreStored{}, fmt.Errorf("unexpected base")
	}
	return ncNumcoreStored{Raw: bytes.NewReader(r.raw), Lay: r.lay}, nil
}
func (r bf16290Resolver) Aux(ctx context.Context, id ncNumcoreID) ([]byte, error) {
	return nil, fmt.Errorf("unexpected auxiliary")
}
func bf16290Sig(l *ncNumcoreLayout) [32]byte {
	ts := slices.Clone(l.T)
	slices.SortFunc(ts, func(a, b ncNumcoreTensor) int { return bytes.Compare([]byte(a.Name), []byte(b.Name)) })
	var b []byte
	for _, t := range ts {
		b = binary.AppendUvarint(b, uint64(len(t.Name)))
		b = append(b, t.Name...)
		b = binary.AppendUvarint(b, uint64(t.DT))
		b = binary.AppendUvarint(b, uint64(t.Len))
		b = binary.AppendUvarint(b, uint64(t.Cols))
	}
	return sha256.Sum256(b)
}
func TestBacklogBF16290ContentScopes(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_289_ROOT")
	base, e := os.ReadFile(filepath.Join(root, "base-subset.safetensors"))
	if e != nil {
		t.Fatal(e)
	}
	target, e := os.ReadFile(filepath.Join(root, "instruct-subset.safetensors"))
	if e != nil {
		t.Fatal(e)
	}
	control, e := os.ReadFile(filepath.Join(root, "different-layout.safetensors"))
	if e != nil {
		t.Fatal(e)
	}
	other := []struct {
		bucket, key string
		data        []byte
	}{{"b", "stable/model.safetensors", base}, {"b", "canary/model.safetensors", target}, {"b", "unrelated/model.safetensors", control}, {"other", "private/model.safetensors", base}}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"b", "other"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	for _, o := range other {
		if _, e = seal199Put(s, o.bucket, o.key, o.data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	targetSHA, baseSHA := sha256.Sum256(target), sha256.Sum256(base)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", AllowDelta: true, MaxBases: 1, Workers: 2, Candidates: 2}, Profile: "archive", Algorithm: "global", noPlanCache: true, scopes: []optScope{{Bucket: "b", Prefix: "canary/"}}}
	g, e := s.rgBuild(t.Context(), pol.norm())
	if e != nil {
		t.Fatal(e)
	}
	v, ok := g.idx[targetSHA]
	if !ok {
		g.close()
		t.Fatal("scoped target")
	}
	before, _ := g.zn7FamilyNear(v)
	if len(before) != 0 {
		g.close()
		t.Fatal("baseline unexpectedly sees arbitrary-directory peers")
	}
	g.close()
	// Independent bounded reference: only same bucket and exact layout signature,
	// no additional access or namespace behavior changes. Uses actual native
	// verified model header reads. The existing directory and byte budgets apply.
	_, m, e := s.HeadObject("b", "canary/model.safetensors")
	if e != nil {
		t.Fatal(e)
	}
	targetInfo := s.authZN7InfoFor(m)
	if targetInfo == nil {
		t.Fatal("native layout")
	}
	sig := bf16290Sig(targetInfo.lay)
	var expanded []optScope
	var compared, matched int
	var logical int64
	e = s.eachLiveManifest(nil, func(lm liveMan) error {
		if lm.bucket != "b" || lm.key == "canary/model.safetensors" || lm.man.TotalLength < zn7MinObject {
			return nil
		}
		info := s.authZN7InfoFor(lm.man)
		if info == nil {
			return nil
		}
		compared++
		if bf16290Sig(info.lay) != sig {
			return nil
		}
		sc := optScopeOf(nsKey(lm.bucket, lm.key))
		if slices.Contains(expanded, sc) {
			return nil
		}
		if len(expanded) >= optSiblingDirs || logical+lm.man.TotalLength > optSiblingBytes {
			return nil
		}
		logical += lm.man.TotalLength
		expanded = append(expanded, sc)
		matched++
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if compared != 2 || matched != 1 || len(expanded) != 1 || expanded[0] != (optScope{Bucket: "b", Prefix: "stable/"}) {
		t.Fatal("exact bounded scope", compared, matched, expanded)
	}
	pol.scopes = append(pol.scopes, expanded...)
	g, e = s.rgBuild(t.Context(), pol.norm())
	if e != nil {
		t.Fatal(e)
	}
	defer g.close()
	v, ok = g.idx[targetSHA]
	if !ok {
		t.Fatal("target")
	}
	u, ok := g.idx[baseSHA]
	if !ok {
		t.Fatal("real peer")
	}
	near, _ := g.zn7FamilyNear(v)
	if !slices.Contains(near, u) {
		t.Fatal("actual native family candidate", near)
	}
	if _, ok := g.idx[sha256.Sum256(control)]; ok {
		t.Fatal("different layout selected")
	}
	// Run actual same-family native predictor over the admitted scope; compare
	// with base-less target and re-decode from its exact public-model base.
	lay := g.zn7Info(v).lay
	var standalone, delta bytes.Buffer
	if _, e = ncNumcoreEncode(t.Context(), &standalone, bytes.NewReader(target), lay, nil, nil, nil, ncNumcoreEncOpts{Workers: 2}); e != nil {
		t.Fatal(e)
	}
	tgt, inputs, cands, done := g.zn7Inputs(t.Context(), v, []int32{u})
	defer done()
	st, e := ncNumcoreEncode(t.Context(), &delta, tgt, lay, inputs, cands, nil, ncNumcoreEncOpts{Workers: 2})
	if e != nil {
		t.Fatal(e)
	}
	obj, e := ncNumcoreOpenObject(bytes.NewReader(delta.Bytes()), int64(delta.Len()))
	if e != nil {
		t.Fatal(e)
	}
	bl, e := authZN7Layout(bytes.NewReader(base), int64(len(base)))
	if e != nil {
		t.Fatal(e)
	}
	rv := bf16290Resolver{ncNumcoreID(baseSHA), base, bl}
	h := sha256.New()
	if _, e = obj.DecodeTo(t.Context(), h, rv, ncNumcoreDecOpts{Workers: 2}); e != nil || !bytes.Equal(h.Sum(nil), targetSHA[:]) {
		t.Fatal("native exact predictor", e)
	}
	for _, off := range []int64{0, 65536, 1 << 20, int64(len(target)) - 4096} {
		data, _, e := obj.ReadRange(t.Context(), off, 4096, rv, ncNumcoreDecOpts{Workers: 2})
		if e != nil || !bytes.Equal(data, target[off:off+4096]) {
			t.Fatal("exact range", e)
		}
	}
	verify, e := s.Verify(true)
	if e != nil || !verify.OK() {
		t.Fatal(e, verify.Issues)
	}
	t.Logf("baseline_peers=%d layout_reads=%d admitted_scopes=%d admitted_bytes=%d actual_native_peers=%d standalone=%d same_layout_delta=%d encoded_windows=%d whole_exact=true", len(before), compared, matched, logical, len(near), standalone.Len(), delta.Len(), st.Windows)
}
