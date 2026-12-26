package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeSelectedSnapshotProof1720(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	s.writeManifestPages = true
	s.writeSnapCatalogs = true
	for _, count := range []int{16, 512} {
		bucket := fmt.Sprintf("fixture-%d", count)
		ok(s.CreateBucket(bucket))
		var sources []ComposeSource
		for i := range count {
			k := fmt.Sprintf("group/key-%04d", i)
			_, e = s.PutObject(bucket, k, src[i*4096:(i+1)*4096], "", nil)
			ok(e)
			sources = append(sources, ComposeSource{Bucket: bucket, Key: k})
		}
		req := ComposeRequest{Version: 2, Bucket: bucket, Key: "group/large", Sources: sources, CutAtRanges: true}
		state := uint64(1720)
		for range 8192 {
			state = state*6364136223846793005 + 1442695040888963407
			j := int(state>>32) % len(sources)
			req.Ranges = append(req.Ranges, ComposeRange{Source: &j})
		}
		_, e = s.Compose(t.Context(), req)
		ok(e)
		v, e := s.ViewOpen(ViewRequest{Version: viewVersion, View: newUUIDv7(), Members: []ViewMember{{Name: "objects", Kind: "snapshot", Bucket: bucket, Prefix: "group"}}}, nil)
		ok(e)
		m := v.Members[0]
		cat, e := s.snapCatalogAt(m.ID)
		ok(e)
		if (cat != nil) != (count == 512) {
			t.Fatal("expected legacy/catalog geometry")
		}
		var q []SnapshotProofRange
		for i := range 24 {
			q = append(q, SnapshotProofRange{"group/large", int64(i)*8192*4096/24 + 37, 4096})
		}
		q = append(q, SnapshotProofRange{"group/key-0000", 13, 511}, SnapshotProofRange{"group/missing", 0, 200}, SnapshotProofRange{"group/key-0001", 4094, 64}, SnapshotProofRange{"group/key-0001", 8192, 64}, SnapshotProofRange{"group/key-0002", 0, 0})
		want := make([]SnapshotProofResult, len(q))
		var n int64
		for i, r := range q {
			f, e := s.SnapshotOpenFile(m.ID, r.Key)
			if errors.Is(e, errNoSuchKey) {
				continue
			}
			ok(e)
			b := make([]byte, max(0, min(r.Length, f.Size-r.Offset)))
			if len(b) > 0 {
				got, e := f.ReadAt(b, r.Offset)
				if got != len(b) || e != nil && e != io.EOF {
					t.Fatal("native read", got, e)
				}
			}
			want[i] = SnapshotProofResult{true, b}
			n += int64(len(b))
		}
		b := SnapshotProofBudget{ProofBytes: 8 << 20, ResultBytes: n}
		wire, e := s.BuildSnapshotRangeProof(t.Context(), m, q, b)
		ok(e)
		b.ProofBytes = int64(len(wire))
		exact, e := s.BuildSnapshotRangeProof(t.Context(), m, q, b)
		ok(e)
		if !bytes.Equal(wire, exact) {
			t.Fatal("noncanonical wire")
		}
		smaller := b
		smaller.ProofBytes--
		if _, e = s.BuildSnapshotRangeProof(t.Context(), m, q, smaller); e == nil {
			t.Fatal("proof build budget")
		}
		if _, e = VerifySnapshotRangeProof(t.Context(), m, q, smaller, wire); e == nil {
			t.Fatal("proof verify budget")
		}
		smaller = b
		smaller.ResultBytes--
		if _, e = s.BuildSnapshotRangeProof(t.Context(), m, q, smaller); e == nil {
			t.Fatal("result build budget")
		}
		if _, e = VerifySnapshotRangeProof(t.Context(), m, q, smaller, wire); e == nil {
			t.Fatal("result verify budget")
		}
		wrong := m
		wrong.ID = newUUIDv7()
		if _, e = VerifySnapshotRangeProof(t.Context(), wrong, q, b, wire); e == nil {
			t.Fatal("wrong root identity")
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e = s.BuildSnapshotRangeProof(ctx, m, q, b); !errors.Is(e, context.Canceled) {
			t.Fatal("cancel build")
		}
		if _, e = VerifySnapshotRangeProof(ctx, m, q, b, wire); !errors.Is(e, context.Canceled) {
			t.Fatal("cancel verify")
		}
		if _, e = s.BuildSnapshotRangeProof(t.Context(), m, []SnapshotProofRange{{"outside", 0, 1}}, b); e == nil {
			t.Fatal("outside member")
		}
		ok(s.ViewEnd(v.View, nil))
		got, e := VerifySnapshotRangeProof(t.Context(), m, q, b, wire)
		ok(e)
		if len(got) != len(want) {
			t.Fatal("response length")
		}
		for i, x := range got {
			if x.Present != want[i].Present || !bytes.Equal(x.Data, want[i].Data) {
				t.Fatal("offline result", i)
			}
		}
		t.Logf("snapshot1720 objects=%d catalog=%t request=%d proof=%d verified exact native and offline, budgets/cancellation, missing/EOF", count, cat != nil, n, len(wire))
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
}
