package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type lr27Object struct {
	key  string
	body []byte
}
type lr27Format struct {
	name                               string
	j2, journalBin, manifestBin, loose bool
}

func lr27Cohorts(t *testing.T, dir string) map[string][]lr27Object {
	t.Helper()
	var files []lr24File
	list, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(list, &files); e != nil {
		t.Fatal(e)
	}
	cohorts := make(map[string][]lr27Object)
	for _, f := range files {
		raw, e := os.ReadFile(filepath.Join(dir, f.Name))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != f.SHA256 {
			t.Fatalf("fixture %s: %v/digest", f.Name, e)
		}
		gr, e := gzip.NewReader(bytes.NewReader(raw))
		if e != nil {
			t.Fatal(e)
		}
		tr := tar.NewReader(gr)
		var counts [4]int
		var tagged []lr27Object
		for {
			h, e := tr.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if h.Typeflag != tar.TypeReg || h.Size < 0 || h.Size > 4096 {
				continue
			}
			bin := 3
			switch {
			case h.Size < 32:
				bin = 0
			case h.Size < 256:
				bin = 1
			case h.Size < 1024:
				bin = 2
			}
			if counts[bin] >= 32 {
				continue
			}
			b, e := io.ReadAll(tr)
			if e != nil || int64(len(b)) != h.Size {
				t.Fatalf("tar %s: %v", f.Name, e)
			}
			key := fmt.Sprintf("live/b%d-%03d", bin, counts[bin])
			if counts[bin]%3 == 1 {
				key = "expire/" + strings.TrimPrefix(key, "live/")
			}
			tagged = append(tagged, lr27Object{key, b})
			counts[bin]++
		}
		if e := gr.Close(); e != nil {
			t.Fatal(e)
		}
		t.Logf("LR27CORPUS family=%s bins=%v", f.Name, counts)
		cohorts[strings.TrimSuffix(f.Name, ".tar.gz")] = tagged
	}
	for _, dup := range []bool{false, true} {
		name := "unique"
		if dup {
			name = "shared"
		}
		var v []lr27Object
		for _, n := range []int{0, 16, 64, 256, 1024, 4096} {
			for i := 0; i < 32; i++ {
				seed := uint64(i) + 7
				if dup {
					seed = 7
				}
				r := rand.New(rand.NewPCG(uint64(n), seed))
				b := make([]byte, n)
				for off := 0; off < n; off += 8 {
					x := r.Uint64()
					for j := 0; j < 8 && off+j < n; j++ {
						b[off+j] = byte(x >> (8 * j))
					}
				}
				prefix := "live"
				if i%3 == 1 {
					prefix = "expire"
				}
				v = append(v, lr27Object{fmt.Sprintf("%s/s%04d-%03d", prefix, n, i), b})
			}
		}
		cohorts[name] = v
	}
	return cohorts
}

func lr27Measure(t *testing.T, s *Store, dir, phase string) StatsResult {
	t.Helper()
	x, e := s.computeStats(statsScope{})
	if e != nil {
		t.Fatal(e)
	}
	type sizes struct {
		n, blocks int64
		files     int
	}
	files := make(map[string]sizes)
	e = filepath.Walk(dir, func(p string, f os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if !f.Mode().IsRegular() {
			return nil
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		group := strings.Split(rel, string(os.PathSeparator))[0]
		if !strings.Contains(rel, string(os.PathSeparator)) {
			group = "root"
		}
		a := files[group]
		a.files++
		a.n += f.Size()
		a.blocks += f.Sys().(*syscall.Stat_t).Blocks * 512
		files[group] = a
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	var total sizes
	for _, v := range files {
		total.n += v.n
		total.blocks += v.blocks
		total.files += v.files
	}
	byPath := make(map[string][3]int64)
	for k, v := range files {
		byPath[k] = [3]int64{v.n, v.blocks, int64(v.files)}
	}
	b, e := json.Marshal(byPath)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("LR27STAGE phase=%s objects=%d histories=%d logical=%d uniq=%d manifests=%d journal=%d pack=%d dead=%d stat=%d bytes=%d alloc=%d files=%d path=%s", phase, x.CurrentObjectCount, x.HistoricalVersionCount, x.LogicalCurrentBytes, x.UniqueReachableChunkBytes, x.ManifestFileBytes, x.JournalFileBytes, x.PackFileBytes, x.PackedDeadBytes, x.ActualStoreFileBytes, total.n, total.blocks, total.files, b)
	return x
}

func lr27Signed(t *testing.T, s *Store, objects []lr27Object, marks map[string]string, gone string) {
	t.Helper()
	srv, sign := newTestServerAndSignerFor(t, s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	n := 0
	for i, o := range objects {
		mark, ok := marks[o.key]
		if !ok || (i%5 != 0 && len(o.body) > 1) {
			continue
		}
		for _, part := range []bool{false, true} {
			if part && len(o.body) < 2 {
				continue
			}
			h := map[string]string{}
			want := o.body
			code := 200
			if part {
				want = want[:len(want)/2]
				code = 206
				h["Range"] = fmt.Sprintf("bytes=0-%d", len(want)-1)
			}
			r := doSignedRequest(t, ts.Client(), ts.URL, sign, "GET", "/b/"+o.key, nil, h)
			got, e := io.ReadAll(r.Body)
			r.Body.Close()
			if e != nil || r.StatusCode != code || !bytes.Equal(got, want) || r.Header.Get("Content-Length") != strconv.Itoa(len(want)) || r.Header.Get("x-amz-meta-lr27") != mark {
				t.Fatalf("signed %s status=%d mark=%q len=%d/%d err=%v", o.key, r.StatusCode, r.Header.Get("x-amz-meta-lr27"), len(got), len(want), e)
			}
			n++
		}
	}
	r := doSignedRequest(t, ts.Client(), ts.URL, sign, "GET", "/b/"+gone, nil, nil)
	r.Body.Close()
	if r.StatusCode != 404 {
		t.Fatalf("gone: status %d", r.StatusCode)
	}
	t.Logf("LR27SIGNED count=%d expired=404", n)
}

func lr27Lane(t *testing.T, objects []lr27Object, f lr27Format) {
	t.Helper()
	journal := "j1"
	if f.j2 {
		journal = "j2"
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", journal)
	seg := "on"
	if f.loose {
		seg = "off"
	}
	t.Setenv("ZEROS3_SMALL_OBJECT_STORAGE", seg)
	oldSegments := smallObjectSegments
	smallObjectSegments = !f.loose
	t.Cleanup(func() { smallObjectSegments = oldSegments })
	l := &repLab{t: t, dir: t.TempDir(), mode: repModeOff}
	t.Cleanup(l.close)
	open := func(activate bool) {
		s, e := openStoreWithFeatures(l.dir, true, nsCheckpointDefault(), true, false, false, storeResearch{binary: activate && f.journalBin})
		if e != nil {
			t.Fatal(e)
		}
		l.s = s
		s.setRepMode(repModeOff)
		s.writeBinaryManifests = f.manifestBin
		s.writeBinaryJournal = f.journalBin
		if (s.journal.group != nil) != f.j2 || s.segmentsEnabled() == f.loose {
			t.Fatalf("wrong features: group=%t seg=%t", s.journal.group != nil, s.segmentsEnabled())
		}
	}
	open(true)
	if e := l.s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	marks := map[string]string{}
	put := func(o lr27Object, mark string) {
		if _, e := l.s.PutObject("b", o.key, o.body, "application/octet-stream", map[string]string{"lr27": mark}); e != nil {
			t.Fatal(e)
		}
		marks[o.key] = mark
	}
	var anchor lr27Object
	for _, o := range objects {
		if len(o.body) > 0 {
			anchor = lr27Object{"expire/anchor/held", o.body}
			break
		}
	}
	if len(anchor.body) == 0 {
		t.Fatal("empty fixture")
	}
	objects = append(append([]lr27Object(nil), objects...), anchor)
	start := time.Now()
	for _, o := range objects {
		put(o, "initial")
	}
	l.s.sealSegments()
	t.Logf("LR27INGEST n=%d ns=%d", len(objects), time.Since(start).Nanoseconds())
	lr27Measure(t, l.s, l.dir, "current")
	ent, e := l.s.captureSnapshotEntries("b", "expire/anchor")
	if e != nil || len(ent) != 1 {
		t.Fatalf("snapshot capture n=%d: %v", len(ent), e)
	}
	if e = l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}); e != nil {
		t.Fatal(e)
	}
	for i, o := range objects {
		if i%5 == 0 && strings.HasPrefix(o.key, "live/") {
			put(o, "changed")
		}
	}
	l.s.sealSegments()
	if lr27Measure(t, l.s, l.dir, "churn").HistoricalVersionCount == 0 {
		t.Fatal("no historical versions")
	}
	var gone string
	for _, o := range objects {
		if strings.HasPrefix(o.key, "expire/") {
			if e = l.s.DeleteObject("b", o.key); e != nil {
				t.Fatal(e)
			}
			delete(marks, o.key)
			gone = o.key
		}
	}
	l.close()
	zero := 0
	for _, p := range []string{"expire/", "live/"} {
		if _, e = pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Prefix: p, KeepLast: &zero}, true); e != nil {
			t.Fatal(e)
		}
	}
	open(false)
	lr27Measure(t, l.s, l.dir, "expired")
	for i := 0; i < 2; i++ {
		op := defaultMaintOptions()
		op.MaxRewriteBytes = 4 << 20
		op.Wait = 3 * time.Second
		r, e := l.s.maintainOnline(context.Background(), op)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > op.MaxRewriteBytes {
			t.Fatalf("maintenance %+v: %v", r, e)
		}
		t.Logf("LR27MAINT pass=%d rewrite=%d", i, r.RewriteSourceBytes)
	}
	l.close()
	open(false)
	if x := lr27Measure(t, l.s, l.dir, "retained"); x.HistoricalVersionCount != 0 || x.CurrentObjectCount != len(marks) {
		t.Fatalf("wrong roots: versions=%d current=%d want=%d", x.HistoricalVersionCount, x.CurrentObjectCount, len(marks))
	}
	// Adaptive control after the scored default passes: the same store gets one
	// deliberately generous density limit, with no change to its I/O budget.
	if os.Getenv("LR27_HIGH_REPACK") == "1" {
		op := defaultMaintOptions()
		op.MaxLivePercent = 90
		op.MaxRewriteBytes = 4 << 20
		op.Wait = 3 * time.Second
		r, e := l.s.maintainOnline(context.Background(), op)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > op.MaxRewriteBytes {
			t.Fatalf("high-threshold maintenance %+v: %v", r, e)
		}
		l.close()
		open(false)
		lr27Measure(t, l.s, l.dir, "high-repack")
		t.Logf("LR27HIGH candidates=%d rewrite=%d held=%d", r.CandidatePacks, r.RewriteSourceBytes, r.HeldPacks)
	}

	var samples [][]byte
	for _, o := range objects {
		if _, ok := marks[o.key]; !ok {
			continue
		}
		root, _, e := l.s.HeadObject("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		b, e := l.s.loadManifestBytes(root.manifestUUID, root.manifestSHA256)
		if e != nil || sha256.Sum256(b) != root.manifestSHA256 || bytes.HasPrefix(b, []byte("ZMF2")) != f.manifestBin {
			t.Fatalf("authenticated format %s: %v: %x", o.key, e, b[:min(4, len(b))])
		}
		samples = append(samples, b)
	}
	lr27Codec(t, samples)
	lr24Read(t, l, ent[0], anchor.body)
	lr27Signed(t, l.s, objects, marks, gone)
	v, e := l.s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify %+v: %v", v, e)
	}
}

func TestLR27TinyObjects(t *testing.T) {
	dir := os.Getenv("LR27_CORPUS")
	if dir == "" {
		t.Skip("set LR27_CORPUS")
	}
	cases := lr27Cohorts(t, dir)
	for _, family := range []string{"zstd-1.5.7", "libarchive-3.8.10", "curl-8.10.0", "unique", "shared"} {
		if len(cases[family]) < 32 {
			t.Fatalf("insufficient fixture %s", family)
		}
		t.Run(family, func(t *testing.T) {
			for _, f := range []lr27Format{
				{name: "seg-json"}, {name: "seg-mbin", manifestBin: true}, {name: "j2-json", j2: true},
				{name: "j2-jbin", j2: true, journalBin: true}, {name: "j2-both", j2: true, journalBin: true, manifestBin: true},
				{name: "loose-json", loose: true},
			} {
				t.Run(f.name, func(t *testing.T) { lr27Lane(t, cases[family], f) })
			}
		})
	}
}
