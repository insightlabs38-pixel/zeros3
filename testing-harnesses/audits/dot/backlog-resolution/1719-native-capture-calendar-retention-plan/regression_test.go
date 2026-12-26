package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeCaptureRetentionPlan1719(t *testing.T) {
	if os.Getenv("ZS_RETENTION_PLAN_CLI") == "1" {
		for i, a := range os.Args {
			if a == "--" {
				runCapture(os.Args[i+1:])
				os.Exit(0)
			}
		}
		t.Fatal("CLI args")
	}
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	ok(e)
	defer func() { s.Close() }()
	ok(s.CreateBucket("fixture"))
	_, e = s.PutObject("fixture", "file", []byte("exact original body"), "", nil)
	ok(e)
	orig, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: newUUIDv7(), New: true, Name: "source", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "source", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
	ok(e)
	series := newUUIDv7()
	// Build actual capture tree records with real member commitments and
	// deliberately controlled timestamps not obtainable by waiting for months.
	dates := []string{"2026-12-26T12:00:00Z", "2025-12-31T23:00:00Z", "2026-01-01T00:00:00Z", "2026-01-05T00:00:00Z", "2026-12-31T23:00:00Z", "2027-01-01T00:01:00Z", "2027-01-03T23:59:00Z", "2027-01-04T00:00:00Z", "2027-01-04T00:00:00Z", "2027-02-02T00:00:00Z", "2025-01-01T00:00:00Z"}
	var rows []*CaptureResult
	for i, date := range dates {
		var w *FileTree
		if i == 0 {
			w, e = s.fileTreeNewOnly(series)
		} else {
			w, e = s.FileTreeOpen(series, uint64(i))
		}
		ok(e)
		rec := orig.CaptureRecord
		rec.Series = series
		rec.Generation = uint64(i + 1)
		rec.Operation = newUUIDv7()
		rec.Created, e = time.Parse(time.RFC3339, date)
		ok(e)
		rec.Members = slices.Clone(rec.Members)
		rec.Members[0].Made = false
		ok(rec.write(w))
		r, e := w.Commit()
		ok(e)
		ok(w.Close())
		c, e := s.CaptureAt(series, r.Gen, true)
		ok(e)
		if len(c.Missing) != 0 {
			t.Fatal(c.Missing)
		}
		rows = append(rows, c)
	}
	asof, e := time.Parse(time.RFC3339, "2027-02-01T00:00:00Z")
	ok(e)
	policy := CaptureRetentionPolicy{KeepLast: 1, Daily: 2, Weekly: 2, Monthly: 3, Yearly: 3, AsOf: asof, Protect: []CaptureRetentionPin{{Generation: 3, Commitment: rows[2].Commitment}}}
	p, e := s.CapturePlanRetention(t.Context(), series, policy)
	ok(e)
	var eligible []uint64
	for _, r := range p.Entries {
		if r.Eligible {
			eligible = append(eligible, r.Generation)
		}
	}
	if !slices.Equal(eligible, []uint64{8, 6, 1}) {
		t.Fatal("cohort selection", eligible, p.Entries)
	}
	check := func(gen uint64, reason string) {
		t.Helper()
		for _, r := range p.Entries {
			if r.Generation == gen && slices.Contains(r.Reasons, reason) {
				return
			}
		}
		t.Fatal("missing reason", gen, reason)
	}
	check(11, "newest")
	check(10, "uncertain-time")
	check(9, "weekly")
	check(7, "weekly")
	check(4, "monthly")
	check(2, "yearly")
	check(3, "protected")
	// Same exact input independent of enumeration order and timezone offset.
	reverse := slices.Clone(rows)
	slices.Reverse(reverse)
	q := policy
	q.AsOf = q.AsOf.In(time.FixedZone("offset", -5*3600))
	p2, e := captureRetentionRows(series, q, reverse)
	ok(e)
	if p2.Digest != p.Digest {
		t.Fatal("noncanonical plan")
	}
	bad := policy
	bad.Protect = []CaptureRetentionPin{{3, rows[3].Commitment}}
	if _, e = s.CapturePlanRetention(t.Context(), series, bad); e == nil {
		t.Fatal("wrong exact pin")
	}
	bad = policy
	bad.KeepLast = 0
	if _, e = s.CapturePlanRetention(t.Context(), series, bad); e == nil {
		t.Fatal("zero keep")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e = s.CapturePlanRetention(ctx, series, policy); !errors.Is(e, context.Canceled) {
		t.Fatal("cancel", e)
	}
	before, e := s.FileTreeGenerations(series)
	ok(e)
	ok(s.Close())
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCaptureRetentionPlan1719$", "--", "retention-plan", "-store", root, "-keep", "1", "-daily", "2", "-weekly", "2", "-monthly", "3", "-yearly", "3", "-as-of", asof.Format(time.RFC3339), "-protect", fmt.Sprintf("3:%s", rows[2].Commitment), series)
	cmd.Env = append(os.Environ(), "ZS_RETENTION_PLAN_CLI=1")
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("native CLI %s %v", out, e)
	}
	var cli CaptureRetentionPlan
	ok(json.Unmarshal(out, &cli))
	if cli.Digest != p.Digest {
		t.Fatal("CLI not exact", cli.Digest, p.Digest)
	}
	s, e = OpenStore(root)
	ok(e)
	after, e := s.FileTreeGenerations(series)
	ok(e)
	if !slices.Equal(before, after) {
		t.Fatal("plan removed roots")
	}
	for i, r := range rows {
		got, e := s.CaptureAt(series, uint64(i+1), true)
		ok(e)
		if got.Commitment != r.Commitment || len(got.Missing) != 0 {
			t.Fatal("capture identity")
		}
		f, e := s.SnapshotOpenFile(got.Members[0].ID, "file")
		ok(e)
		b := make([]byte, len("exact original body"))
		n, e := f.ReadAt(b, 0)
		if e != nil || n != len(b) || !bytes.Equal(b, []byte("exact original body")) {
			t.Fatal("member bytes")
		}
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("retention1719 records=%d eligible=%v exact CLI digest=%s, retained future/head/ISO-year boundary/protection, no root changes, deep", len(rows), eligible, p.Digest)
}
