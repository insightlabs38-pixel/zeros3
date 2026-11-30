//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"
)

type df10FaultSource struct {
	repSource
	id      [32]byte
	damaged bool
}

func (s df10FaultSource) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	if id == s.id && !s.damaged {
		return 0, errRepMissing
	}
	n, err := s.repSource.ReadAt(id, p, off)
	if id == s.id && n > 0 {
		p[0] ^= 1
	}
	return n, err
}

func TestDF10ArchiveUnitFailure(t *testing.T) {
	objects := df10Inputs(t, "lua")
	l := df10Seed(t, "lua", "archive", objects)
	target := objects[len(objects)-1]
	rec, err := l.s.authLoad(sha256.Sum256(target.raw))
	mustOK(t, err)
	if rec == nil || rec.Form != authFormRep {
		t.Fatal("expected canonical authority")
	}
	src := l.s.newRepSource(rec.Root.Descs, nil)
	defer src.close()
	body := &authRepBody{rec: rec, c: l.s.newAuthCtx(), depth: 1}
	defer body.c.close()
	env := body.env(src, nil)
	call, err := env.open(rec.Root.Rep)
	mustOK(t, err)
	g, err := gzipRecipe(call.Rep)
	mustOK(t, err)
	plan, err := newGzSeek(call, g)
	mustOK(t, err)
	var id [32]byte
	var off int64
	for i, x := range plan.units {
		if x.size >= gzUnitInline {
			id = x.sha
			off = int64(len(g.header)) + plan.bits[i]/8
			break
		}
	}
	if id == ([32]byte{}) {
		t.Fatal("expected a separate unit component")
	}
	for _, mode := range []string{"legacy", "optimized"} {
		t.Run(mode, func(t *testing.T) {
			df10Schedule(t, mode)
			const n = 4096
			var good bytes.Buffer
			mustOK(t, plan.readRange(call, off, n, &good))
			if !bytes.Equal(good.Bytes(), target.raw[off:off+n]) {
				t.Fatal("good sparse wire differs")
			}
			for _, want := range []error{errRepMissing, errRepMismatch} {
				copyEnv := *env
				copyEnv.Src = df10FaultSource{repSource: src, id: id, damaged: errors.Is(want, errRepMismatch)}
				faultCall, err := copyEnv.open(rec.Root.Rep)
				mustOK(t, err)
				err = plan.readRange(faultCall, off, n, io.Discard)
				if !errors.Is(err, want) {
					t.Fatalf("expected %v, got %v", want, err)
				}
			}
		})
	}
	faults := map[string]bool{hex.EncodeToString(id[:]): true}
	graph, err := l.s.discoverAuthorityRepair(t.Context(), "b", faults, scopedRepairMaxGraphWork)
	mustOK(t, err)
	if len(graph.candidates) == 0 {
		t.Fatal("the selected archive's unit did not reach repair")
	}
	var exported bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(rec.SHA, &exported))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(&exported))
	t.Setenv("ZEROS3_ARCHIVE_BUCKET_REPLAY", "1")
	_, _, err = dst.s.authProveContext(t.Context(), mustLoad(t, dst.s, rec.SHA), nil, 0)
	mustOK(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := dst.s.authProveContext(ctx, mustLoad(t, dst.s, rec.SHA), nil, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled proof returned %v", err)
	}
}
