//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"slices"
	"testing"
)

func TestDF9BoundedPublication(t *testing.T) {
	root := os.Getenv("ZEROS3_DF9_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned tzdata releases")
	}
	objects := df9FixtureObjects(t, root, "development")["tzdata"]
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, object := range objects {
		l.put(object.key, object.raw)
	}
	ctx := t.Context()
	inputs := df8DetachedInputs(l, objects)
	plans, err := parseDetachedDeflate(ctx, inputs)
	mustOK(t, err)
	price := newCompressor(true)
	catalog, err := buildDetachedDeflateCatalog(ctx, inputs, plans, 1024, price)
	mustOK(t, err)
	pages, table, err := detachedDeflateMakePages(ctx, catalog.cells)
	mustOK(t, err)
	for _, mode := range []string{"canceled", "absent-dependency", "bad-record", "proof-failure"} {
		t.Run(mode, func(t *testing.T) {
			raw := make([]bool, len(plans[0].blocks))
			first, err := materializeDetachedDeflate(ctx, inputs[0], plans[0], pages, table, raw)
			mustOK(t, err)
			good, err := detachedDeflateCandidate(ctx, inputs[1], plans[1], pages, table, price)
			mustOK(t, err)
			bad := *good
			bad.records = maps.Clone(good.records)
			badRoot := *good.root
			bad.root = &badRoot
			b, err := unmarshalRep(bad.records[badRoot.Rep], repProdLimits)
			mustOK(t, err)
			useCtx := ctx
			switch mode {
			case "canceled":
				c, cancel := context.WithCancel(ctx)
				cancel()
				useCtx = c
				_, err := materializeDetachedDeflate(c, inputs[0], plans[0], pages, table, raw)
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("materialize cancellation = %v", err)
				}
			case "absent-dependency":
				b.Members[0].SHA = sha256.Sum256([]byte("absent decision page"))
				body, err := b.marshal()
				mustOK(t, err)
				badRoot.Rep = sha256.Sum256(body)
				bad.records[badRoot.Rep] = body
			case "bad-record":
				size := len(bad.records[badRoot.Rep])
				badRoot.Rep = sha256.Sum256([]byte("invalid candidate record digest"))
				bad.records[badRoot.Rep] = bytes.Repeat([]byte{9}, size)
			case "proof-failure":
				badRoot.ObjSize--
			}
			proved, _, err := df9StageProve(useCtx, l, []*compiledAuthCandidate{first, &bad})
			if err == nil || proved != nil {
				t.Fatalf("unproved cohort became publishable: %d, %v", len(proved), err)
			}
			for _, o := range objects {
				rec, err := l.s.authLoad(sha256.Sum256(o.raw))
				mustOK(t, err)
				if rec != nil {
					t.Fatalf("unproved authority was published for %s", o.key)
				}
			}
		})
	}

	// Source-count refusal is checked before building the packets;
	// build an oversized source address list even though the fixture is small.
	excess := slices.Clone(plans[0].blocks)
	excess[0].uses = nil
	pageOverflow := make([][]byte, bitPatchMaxSourceRecords)
	for i := range pageOverflow {
		pageOverflow[i] = []byte{1}
		excess[0].uses = append(excess[0].uses, detachedDeflateUse{cell: &detachedDeflateCell{page: i}})
	}
	over := plans[0]
	over.blocks = excess
	mask := make([]bool, len(excess))
	mask[0] = true
	if c, err := materializeDetachedDeflate(ctx, inputs[0], over, pageOverflow, table, mask); c != nil || !errors.Is(err, errRepLimit) {
		t.Fatalf("source-record overflow returned %v %v", c, err)
	}
	l.offline(func() {})
	l.verifyOK("unproved DF9 cohort leaves original authorities valid")
	l.exact("unproved DF9 cohort leaves original signed output")
}

func TestDF9SelectedClosureTransfer(t *testing.T) {
	root := os.Getenv("ZEROS3_DF9_DEVELOPMENT")
	if root == "" {
		t.Skip("requires pinned tzdata releases")
	}
	objects := df9FixtureObjects(t, root, "development")["tzdata"]
	l := newAuthLab(t)
	mustOK(t, l.s.ensureFeature(agFeature))
	for _, o := range objects {
		l.put(o.key, o.raw)
	}
	ctx := t.Context()
	inputs := df8DetachedInputs(l, objects)
	plans, err := parseDetachedDeflate(ctx, inputs)
	mustOK(t, err)
	price := newCompressor(true)
	catalog, err := buildDetachedDeflateCatalog(ctx, inputs, plans, 4096, price)
	mustOK(t, err)
	pages, table, err := detachedDeflateMakePages(ctx, catalog.cells)
	mustOK(t, err)
	frames, priced := df9BuildFrames(t, plans, pages, price)
	active, _ := df9Selections(frames, priced, 2)
	var masks [3][]bool
	for i, f := range frames {
		masks[f.root] = append(masks[f.root], active["visible"][i])
	}
	var candidates []*compiledAuthCandidate
	for i, p := range plans {
		c, err := materializeDetachedDeflate(ctx, inputs[i], p, pages, table, masks[i])
		mustOK(t, err)
		df8AssertDetached(t, l, objects, c)
		candidates = append(candidates, c)
	}
	records, _, err := df9StageProve(ctx, l, candidates)
	mustOK(t, err)
	for _, r := range records {
		mustOK(t, l.s.authPublish(r))
	}
	last := candidates[2]
	rep, err := unmarshalRep(last.records[last.root.Rep], repProdLimits)
	mustOK(t, err)
	layout, err := parseDeflateTranslate(rep.Recipe)
	mustOK(t, err)
	if len(layout.index.Sources) < 3 {
		t.Fatal("selected target has no independent decision page")
	}
	page := layout.index.Sources[1]
	repairs, err := l.s.discoverAuthorityRepair(ctx, "b", map[string]bool{hex.EncodeToString(page[:]): true}, scopedRepairMaxGraphWork)
	mustOK(t, err)
	if len(repairs.candidates) == 0 {
		t.Fatal("selected source page is missing from repair discovery")
	}
	var transfer bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(last.root.ObjSHA, &transfer))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(&transfer))
	_, _, err = dst.s.authProveContext(ctx, mustLoad(t, dst.s, last.root.ObjSHA), nil, 0)
	mustOK(t, err)
	l.offline(func() {})
	l.verifyOK("selected DF9 closure after reopen")
	l.exact("exact signed DF9 output")
	if old := os.Getenv("ZEROS3_DF8_OLD_READER"); old != "" {
		_, err = l.s.finishAuthorityArchivePlacement(ctx, 0, true, 0)
		mustOK(t, err)
		l.close()
		out, stderr, exit := runZeros3CLI(t, old, "verify", "-deep", "-store", l.dir)
		if exit != 0 {
			t.Fatalf("DF8 reader returned %d: %s %s", exit, out, stderr)
		}
		df0Log(t, "DF9_OLD_READER", map[string]any{"exit": exit, "cell_size": 4096})
	}
}
