package main

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func df3Gzip(t *testing.T, raw []byte, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	w, err := gzip.NewWriterLevel(&b, 6)
	mustOK(t, err)
	w.Name = name
	_, err = w.Write(raw)
	mustOK(t, err)
	mustOK(t, w.Close())
	return b.Bytes()
}

func TestDF3CompiledOptimizer(t *testing.T) {
	l := newAuthLab(t)
	raw := genRandomBytes(306, 240<<10)
	base := df3Gzip(t, raw, "base")
	target := df3Gzip(t, raw, "target")
	l.put("history/0", base)
	l.put("history/1", target)
	pol := OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, Order: "oldest"}, Profile: "archive", CompiledTransforms: true}
	dry, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if len(dry.Changes) == 0 || dry.Applied != 0 {
		t.Fatalf("unexpected compiled dry run: %+v", dry.Changes)
	}
	pol.Apply = true
	apply, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if apply.Applied == 0 {
		t.Fatalf("no compiled candidate published: %+v", apply.Changes)
	}
	mustOK(t, l.s.DeleteObject("b", "history/0"))
	delete(l.want, "history/0")
	l.offline(func() {
		_, err := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", KeepLast: pruneKeep(0)}, true)
		mustOK(t, err)
	})
	_, err = l.s.finishAuthorityArchive(t.Context(), 0)
	mustOK(t, err)
	l.exact("native compiled survivor")
	l.verifyOK("native compiled survivor")
	if got := gf2SignedReader(t, l)("history/1", 120001, 4096); !bytes.Equal(got, target[120001:124097]) {
		t.Fatal("signed compiled range differs")
	}
	pol.MigrationWeight = 0.25
	next, err := l.s.AuthorityOptimize(t.Context(), pol)
	mustOK(t, err)
	if next.Options < 2 {
		t.Fatal("survivor reoptimization lacks a direct alternative")
	}
	l.exact("native reoptimization")
}
