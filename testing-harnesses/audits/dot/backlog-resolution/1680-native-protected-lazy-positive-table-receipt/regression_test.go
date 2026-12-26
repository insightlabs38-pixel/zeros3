package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogReceiptCLI1680(t *testing.T) {
	if os.Getenv("ZS_TEST_RECEIPT_1680") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runProtect(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing arguments")
}

func TestBacklogProtectedExtract1680(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	var target, other []byte
	for i := 0; i < 48; i++ {
		body := source[i*(128<<10) : (i+1)*(128<<10)]
		_, e = s.PutObject("reference", fmt.Sprintf("body/%02d", i), body, "application/octet-stream", nil)
		ok(e)
		if i == 2 {
			target = body
		}
		if i == 37 {
			other = body
		}
		if i%2 == 1 {
			s.sealSegments()
		}
	}
	_, e = s.PutObject("reference", "empty", nil, "application/octet-stream", nil)
	ok(e)
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 512 << 10
	opt.MinBytes = 32 << 10
	opt.PackSmall = true
	_, e = s.compactLive(rr.liveSet(), opt)
	ok(e)
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Uncovered != 0 {
		t.Fatalf("native generation %+v", rep)
	}
	a, e := protectIssueBodyReceipt(context.Background(), s, "reference", "body/02")
	ok(e)
	b, e := protectIssueBodyReceipt(context.Background(), s, "reference", "body/37")
	ok(e)
	empty, e := protectIssueBodyReceipt(context.Background(), s, "reference", "empty")
	ok(e)
	if len(a.Hints) == 0 || len(b.Hints) == 0 {
		t.Fatal("expected native hints")
	}
	t.Logf("receipt1680 issued generation=%d hints=%d/%d sizes=%d/%d", a.Generation, len(a.Hints), len(b.Hints), a.Size, b.Size)
	_, e = s.PutObject("reference", "after-cut", []byte("new"), "text/plain", nil)
	ok(e)
	if _, e = protectIssueBodyReceipt(context.Background(), s, "reference", "after-cut"); e == nil {
		t.Fatal("issued after cut")
	}
	ok(s.Close())
	// Exercise the same CLI dispatcher against an offline source and an exact receipt.
	cli := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogReceiptCLI1680$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZS_TEST_RECEIPT_1680=1")
		return c.CombinedOutput()
	}
	p, e := cli("receipt", "-store", root, "-bucket", "reference", "-key", "body/02")
	if e != nil {
		t.Fatalf("receipt cli %s %v", p, e)
	}
	var c protBodyReceipt
	ok(json.Unmarshal(p, &c))
	if c.ManifestSHA != a.ManifestSHA || c.GenerationSHA != a.GenerationSHA {
		t.Fatal("CLI identity")
	}
	receipt := filepath.Join(dir, "receipt.json")
	ok(os.WriteFile(receipt, p, 0600))
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	check := func(label string, r protBodyReceipt, ds []string, want []byte) {
		t.Helper()
		dest := filepath.Join(dir, label)
		ok(protectExtractBody(context.Background(), ds, r, dest))
		got, e := os.ReadFile(dest)
		ok(e)
		if !bytes.Equal(got, want) {
			t.Fatal("exact body", label)
		}
		if e = protectExtractBody(context.Background(), ds, r, dest); e == nil {
			t.Fatal("replaced existing", label)
		}
	}
	check("all", a, domains, target)
	check("degraded", b, domains[:2], other)
	check("empty-body", empty, domains[:2], nil)
	noHints := b
	noHints.Hints = nil
	check("no-hints", noHints, domains[:2], other)
	wrong := a
	wrong.Hints = map[string]string{}
	var otherID string
	for _, id := range b.Hints {
		otherID = id
		break
	}
	for h := range a.Hints {
		wrong.Hints[h] = otherID
	}
	check("stale-hints", wrong, domains[:2], target)
	output, e := cli("extract", "-receipt", receipt, "-domain", domains[0], "-domain", domains[1], filepath.Join(dir, "cli-body"))
	if e != nil {
		t.Fatalf("extract cli %s %v", output, e)
	}
	got, e := os.ReadFile(filepath.Join(dir, "cli-body"))
	ok(e)
	if !bytes.Equal(got, target) {
		t.Fatal("CLI body")
	}
	reject := func(label string, r protBodyReceipt, ds []string, ctx context.Context) {
		t.Helper()
		dest := filepath.Join(dir, label)
		if e := protectExtractBody(ctx, ds, r, dest); e == nil {
			t.Fatal("unexpected output", label)
		}
		if _, e = os.Stat(dest); !os.IsNotExist(e) {
			t.Fatal("partial destination", label, e)
		}
		temps, e := filepath.Glob(filepath.Join(dir, ".zs-body-*"))
		ok(e)
		if len(temps) != 0 {
			t.Fatal("leaked stage", temps)
		}
	}
	wrongGen := a
	wrongGen.Generation++
	reject("wrong-generation", wrongGen, domains, context.Background())
	wrongSize := a
	wrongSize.Size++
	reject("wrong-size", wrongSize, domains, context.Background())
	wrongSHA := a
	wrongSHA.BodySHA = b.BodySHA
	reject("wrong-sha", wrongSHA, domains, context.Background())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reject("cancel", a, domains, ctx)
	// Temporarily remove only ordinary data-pack sets from these disposable
	// real domain directories, not the protected metadata generation. The
	// receipt remains current but independent body bytes are unavailable.
	type moved struct{ from, to string }
	var saved []moved
	for _, domain := range domains {
		base := filepath.Join(domain, protDomainSub, a.Set)
		entries, e := os.ReadDir(base)
		ok(e)
		for _, entry := range entries {
			if _, yes := parseProtFileName(entry.Name()); !yes {
				continue
			}
			from := filepath.Join(base, entry.Name())
			to := from + ".saved"
			ok(os.Rename(from, to))
			saved = append(saved, moved{from, to})
		}
	}
	if len(saved) == 0 {
		t.Fatal("expected native protected data sets")
	}
	reject("unavailable-data", a, domains, context.Background())
	for _, x := range saved {
		ok(os.Rename(x.to, x.from))
	}
	check("after-restored-protection", a, domains, target)
	// One surviving domain may hold enough replicated small packs; no assertion
	// about general K/M insufficiency without verifying that fixture's geometry.
	ok(os.Rename(filepath.Join(dir, "offline"), root))
	s, e = OpenStore(root)
	ok(e)
	rep, e = s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Meta.Seq <= a.Generation {
		t.Fatalf("new cut %+v", rep)
	}
	ok(s.Close())
	reject("expired", a, domains, context.Background())
}

func TestBacklogProtectedOpenSegment1680(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	for i := 0; i < 12; i++ {
		_, e = s.PutObject("reference", fmt.Sprintf("body/%d", i), source[i*(128<<10):(i+1)*(128<<10)], "application/octet-stream", nil)
		ok(e)
	}
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Uncovered != 0 {
		t.Fatalf("native active segment cut %+v", rep)
	}
	var segments int
	for _, x := range s.protMeta.ents {
		if x.kind == protEntFile && strings.HasPrefix(x.path, segDirName+"/") {
			segments++
		}
	}
	if segments == 0 {
		t.Fatal("fixture requires a real captured open segment")
	}
	rc, e := protectIssueBodyReceipt(context.Background(), s, "reference", "body/8")
	ok(e)
	if len(rc.SegmentHints) == 0 {
		t.Fatal("actual segment hints missing")
	}
	t.Logf("segment1680 native cut=%d open_segments=%d segment_hints=%d pack_hints=%d", rc.Generation, segments, len(rc.SegmentHints), len(rc.Hints))
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	want := source[8*(128<<10) : 9*(128<<10)]
	for _, nd := range []int{3, 2} {
		for _, hinted := range []bool{true, false} {
			p, _, e := protRestorePlaces(domains[:nd], rc.Set)
			ok(e)
			src, e := openMendSource(p)
			ok(e)
			use := rc
			if !hinted {
				use.Hints = nil
				use.SegmentHints = nil
			}
			rd, e := newProtBodyReader(context.Background(), p, src, use.Hints, use.SegmentHints, false)
			ok(e)
			var out bytes.Buffer
			ok(rd.write(use, &out))
			if !bytes.Equal(out.Bytes(), want) {
				t.Fatal("actual protected segment exact")
			}
			var helper int64
			var scanned int
			for _, v := range src.r.open {
				helper += v.read
			}
			for _, v := range rd.segments {
				if v.scanned {
					scanned++
				}
			}
			t.Logf("segment1680 domains=%d hinted=%v helper=%d scanned_segments=%d", nd, hinted, helper, scanned)
			if hinted && scanned != 0 {
				t.Fatal("valid segment hint should avoid full scan")
			}
			rd.close()
			src.r.close()
			p.close()
			dest := filepath.Join(dir, fmt.Sprintf("out-%d-%v", nd, hinted))
			ok(protectExtractBody(context.Background(), domains[:nd], use, dest))
			got, e := os.ReadFile(dest)
			ok(e)
			if !bytes.Equal(got, want) {
				t.Fatal("native exact published segment body")
			}
		}
	}
	// Wrong but well-shaped offset is untrusted and cannot change the body.
	wrong := rc
	wrong.SegmentHints = map[string]protBodySegmentHint{}
	for h, v := range rc.SegmentHints {
		v.Offset++
		wrong.SegmentHints[h] = v
	}
	dest := filepath.Join(dir, "wrong-hint")
	ok(protectExtractBody(context.Background(), domains[:2], wrong, dest))
	got, e := os.ReadFile(dest)
	ok(e)
	if !bytes.Equal(got, want) {
		t.Fatal("wrong hint changed body")
	}
}

func TestBacklogProtectedLazyTable1680(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	// Actual native metadata population, not synthetic protected path rows.
	for i := 0; i < 1400; i++ {
		_, e = s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
		ok(e)
	}
	v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
	ok(e)
	w, e := s.VolumeOpenWriter(v.Volume, 0)
	ok(e)
	for i := 0; i < 160; i++ {
		_, e = w.WriteAt(source[i*4096:(i+1)*4096], int64(i%16)*4096)
		ok(e)
		_, e = w.Commit()
		ok(e)
	}
	ok(w.Close())
	tr, e := s.FileTreeCreate()
	ok(e)
	tw, e := s.FileTreeOpen(tr.Tree, 0)
	ok(e)
	for i := 0; i < 160; i++ {
		f, e := tw.OpenFile("body", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
		ok(e)
		_, e = f.WriteAt(source[i*4096:(i+1)*4096], 0)
		ok(e)
		ok(f.Close())
		_, e = tw.Commit()
		ok(e)
	}
	ok(tw.Close())
	bodyA := source[2<<20 : (2<<20)+(128<<10)]
	bodyB := source[4<<20 : (4<<20)+(128<<10)]
	_, e = s.PutObject("reference", "packed", bodyA, "", nil)
	ok(e)
	s.sealSegments()
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	_, e = s.PutObject("reference", "segment", bodyB, "", nil)
	ok(e)
	mark := func() (*liveSet, error) {
		rr, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return rr.liveSet(), nil
	}
	report, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if report.Meta == nil || !report.Meta.Published || report.Uncovered != 0 {
		t.Fatalf("native generation %+v", report)
	}
	g := s.protMeta.gen
	if len(g.Table) < 2 {
		t.Fatal("actual table pieces", len(g.Table))
	}
	a, e := protectIssueBodyReceipt(context.Background(), s, "reference", "packed")
	ok(e)
	b, e := protectIssueBodyReceipt(context.Background(), s, "reference", "segment")
	ok(e)
	if len(a.TableHints) == 0 || len(b.TableHints) == 0 || len(a.Hints) == 0 || len(b.SegmentHints) == 0 {
		t.Fatal("actual receipt hints", len(a.TableHints), len(b.TableHints), len(a.Hints), len(b.SegmentHints))
	}
	t.Logf("lazy1680 cut=%d native_pieces=%d packed_table_hints=%d segment_table_hints=%d", g.Seq, len(g.Table), len(a.TableHints), len(b.TableHints))
	ok(s.Close())
	ok(os.Rename(root, filepath.Join(dir, "offline")))
	for _, nd := range []int{3, 2} {
		for _, x := range []struct {
			name string
			rc   protBodyReceipt
			want []byte
		}{{"pack", a, bodyA}, {"segment", b, bodyB}} {
			for _, mode := range []string{"eager-old-receipt", "lazy-exact", "lazy-wrong"} {
				rc := x.rc
				if mode == "eager-old-receipt" {
					rc.TableHints = nil
				}
				if mode == "lazy-wrong" {
					rc.TableHints = map[string]int{}
					for path, i := range x.rc.TableHints {
						rc.TableHints[path] = (i + 1) % len(g.Table)
					}
				}
				p, _, e := protRestorePlaces(domains[:nd], rc.Set)
				ok(e)
				src, e := openMendSourceMode(p, len(rc.TableHints) == 0, false)
				ok(e)
				rd, e := newProtBodyReader(context.Background(), p, src, rc.Hints, rc.SegmentHints, false, rc.TableHints)
				ok(e)
				var out bytes.Buffer
				ok(rd.write(rc, &out))
				if !bytes.Equal(out.Bytes(), x.want) {
					t.Fatal("actual exact receipt", mode)
				}
				var meta, pack int64
				var reconstructed int
				for _, v := range src.r.open {
					meta += v.read
					reconstructed += v.missed
				}
				for _, v := range rd.cache {
					pack += v.r.read
					reconstructed += v.r.missed
				}
				t.Logf("lazy1680 domains=%d body=%s mode=%s eager_table=%v metadata_helper=%d data_helper=%d reconstructed=%d", nd, x.name, mode, rd.tableLoaded, meta, pack, reconstructed)
				if mode == "lazy-exact" && rd.tableLoaded {
					t.Fatal("valid positive hints should avoid full table")
				}
				if mode == "lazy-wrong" && !rd.tableLoaded {
					t.Fatal("wrong hints did not require full verified table")
				}
				rd.close()
				src.r.close()
				p.close()
				dest := filepath.Join(dir, fmt.Sprintf("out-%d-%s-%s", nd, x.name, mode))
				ok(protectExtractBody(context.Background(), domains[:nd], rc, dest))
				got, e := os.ReadFile(dest)
				ok(e)
				if !bytes.Equal(got, x.want) {
					t.Fatal("actual publication")
				}
			}
		}
	}
}
