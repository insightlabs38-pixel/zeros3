package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type pd395Writer struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w pd395Writer) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}
func (w pd395Writer) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

type pd395Version struct {
	id   string
	sha  [32]byte
	body []byte
}
type pd395Meter struct{ local, remote, source, uploaded, read, req, held, below int64 }

func pd395Put(t *testing.T, s *Store, key string, p []byte) pd395Version {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		t.Fatal(e)
	}
	ent, e := s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
	if e != nil {
		t.Fatal(e)
	}
	return pd395Version{ent.manifestUUID, ent.manifestSHA256, p}
}
func pd395Local(t *testing.T, s *Store) (bytes int64) {
	t.Helper()
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		fi, e := os.Stat(p.path)
		if e != nil {
			t.Fatal(e)
		}
		bytes += fi.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return
}
func pd395Census(t *testing.T, s *Store, arm int, phase string) {
	t.Helper()
	pol, e := loadTierPolicy(s.root)
	if e != nil {
		t.Fatal(e)
	}
	tg := &tierTargets{want: map[string]chunkWant{}}
	rr, e := s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	if e != nil || !rr.OK() {
		t.Fatal(e, rr.Issues)
	}
	loose, e := s.scanLooseLive(rr.ReferencedChunks)
	if e != nil {
		t.Fatal(e)
	}
	st := s.packSnap()
	for i, p := range st.packs {
		if p.open || st.isGone(uint32(i)) {
			continue
		}
		c, e := s.classifyPack(st, int32(i), tg, loose)
		if e != nil {
			t.Fatal(e)
		}
		if c.moved > 0 && p.tier != tierCold && c.movedMask == 1<<tierCold {
			action, _ := s.rebalanceAction(p, c, rebalanceOptions{Compress: true, MinMisplacedPercent: arm})
			t.Logf("arm=%d phase=%s actual_pack=%s size=%d kept_stored=%d cold_misplaced_stored=%d cold_misplaced_logical=%d action=%s", arm, phase, p.id[:12], p.size, c.keepStored, c.movedStored, c.movedLogical, action)
		}
	}
}
func pd395Run(t *testing.T, raw [][]byte, arm int) pd395Meter {
	t.Helper()
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	if e = dst.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{"owned-placement-debt", "local-fixture-only"}
	handler := NewServer(dst, creds, "us-east-1")
	var gets, puts, other, read, uploaded atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			gets.Add(1)
			handler.ServeHTTP(pd395Writer{w, &read}, r)
		case http.MethodPut:
			puts.Add(1)
			if r.ContentLength > 0 {
				uploaded.Add(r.ContentLength)
			}
			handler.ServeHTTP(w, r)
		default:
			other.Add(1)
			handler.ServeHTTP(w, r)
		}
	}))
	defer ts.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	if e = saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "hot"}, {Scope: "history", Bucket: "b", Tier: "cold"}}}); e != nil {
		t.Fatal(e)
	}
	s, e = openStoreWith(dir, true, true, true)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	const piece = 128 << 10
	var all []pd395Version
	for i := 0; i < 4; i++ {
		for k := 0; k < 8; k++ {
			src := raw[i%len(raw)]
			off := ((i*31 + k*7) * piece) % (len(src) - piece)
			// Keep each real source slice distinct across cohorts by including
			// the exact per-object fixture identity in a small prefix.
			data := bytes.Clone(src[off : off+piece])
			copy(data, []byte(fmt.Sprintf("cohort-%d-key-%d-initial", i, k)))
			all = append(all, pd395Put(t, s, fmt.Sprintf("%d/%d", i, k), data))
		}
		s.sealSegments()
	}
	for i := 0; i < 4; i++ {
		// 1, 1, 2 and 3 of each eight-file cohort become historical.
		for k := 0; k < []int{1, 1, 2, 3}[i]; k++ {
			src := raw[(i+1)%len(raw)]
			off := ((i*23 + k*11 + 41) * piece) % (len(src) - piece)
			data := bytes.Clone(src[off : off+piece])
			copy(data, []byte(fmt.Sprintf("cohort-%d-key-%d-replace", i, k)))
			all = append(all, pd395Put(t, s, fmt.Sprintf("%d/%d", i, k), data))
		}
	}
	s.sealSegments()
	pd395Census(t, s, arm, "pre")
	opt := defaultMaintOptions()
	opt.RecompressRaw = false // isolate placement, not ordinary compression that already places every record
	opt.Repack = false
	opt.Compress = false // isolate moving cold bytes from compression of the surviving hot bytes
	opt.Placement = true
	opt.Wait = time.Minute
	opt.MinMisplacedPercent = arm
	var out pd395Meter
	for pass := 0; pass < 4; pass++ {
		rep, e := s.maintainOnline(context.Background(), opt)
		if e != nil {
			t.Fatal(e)
		}
		out.source += rep.RewriteSourceBytes
		if p := rep.Placement; p != nil {
			out.below = p.BelowMisplacedLogicalBytes
			if o := p.Offload; o != nil {
				out.remote += o.ObjectBytes
				out.held = o.HeldBytes
			}
			t.Logf("arm=%d pass=%d before_hold_advance=true packs=%d source=%d deferred_logical=%d remote_bytes=%d held=%d local_allocated=%d", arm, pass, p.Packs, rep.RewriteSourceBytes, out.below, out.remote, out.held, pd395Local(t, s))
		}
	}
	// Controlled age advance of our complete local cold packs only. This is
	// the existing hold's due-time experiment, not real elapsed wall time.
	past := time.Now().Add(-remoteBundleHold - time.Hour)
	for _, p := range s.packSnap().packs {
		if p.tier == tierCold && !p.open && remoteBodyAt(p.path) == nil {
			if e = os.Chtimes(p.path, past, past); e != nil {
				t.Fatal(e)
			}
		}
	}
	for pass := 0; pass < 4; pass++ {
		rep, e := s.maintainOnline(context.Background(), opt)
		if e != nil {
			t.Fatal(e)
		}
		out.source += rep.RewriteSourceBytes
		if p := rep.Placement; p != nil {
			out.below = p.BelowMisplacedLogicalBytes
			if o := p.Offload; o != nil {
				out.remote += o.ObjectBytes
				out.held = o.HeldBytes
			}
		}
	}
	out.local = pd395Local(t, s)
	out.uploaded = uploaded.Load()
	out.read = read.Load()
	out.req = gets.Load() + puts.Load() + other.Load()
	pd395Census(t, s, arm, "final")
	t.Logf("arm=%d final_pack_allocated=%d actual_remote_object_bytes=%d actual_rewrite_source_bytes=%d actual_upload_request_bytes=%d actual_get_response_bytes=%d actual_requests=%d deferred_logical=%d held=%d", arm, out.local, out.remote, out.source, out.uploaded, out.read, out.req, out.below, out.held)
	// Verify current and every retained historical manifest/object through
	// unchanged native served reader (including actual remote bodies).
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range all {
		m, e := s.readVerifiedManifest(v.id, v.sha)
		if e != nil {
			t.Fatal(hex.EncodeToString(v.sha[:]), e)
		}
		sm, e := newServedManifest(m, v.sha)
		if e != nil {
			t.Fatal(e)
		}
		p, e := s.readServedRange(sm, 0, int64(len(v.body)))
		if e != nil || !bytes.Equal(p, v.body) {
			t.Fatal("exact historical/current body", e)
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	return out
}
func TestBacklogPlacementDebt398NoRecode(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var raw [][]byte
	for _, p := range []string{"ingest84/corpus/real-cldr-crd-concat", "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		raw = append(raw, b)
	}
	a := pd395Run(t, raw, 25)
	b := pd395Run(t, raw, 0)
	// Explicit normalized hypothetical economics; charge measured native
	// pack allocations, actual remote payload storage, rewrite input, both
	// transfer directions and request count. No provider-price claims.
	for _, remoteRatio := range []float64{0.1, 0.5, 1.0} {
		for _, writePrice := range []float64{0.01, 0.1, 1} {
			daily := float64(a.local-b.local) - remoteRatio*float64(b.remote-a.remote)
			extra := writePrice*float64(b.source-a.source) + 0.1*float64(b.uploaded-a.uploaded+b.read-a.read) + 65536*float64(b.req-a.req)
			days := math.Inf(1)
			if daily > 0 {
				days = max(0, extra) / daily
			}
			t.Logf("normalized_remote_local_price_ratio=%.2f rewrite_byte_days_per_byte=%.2f local_minus_remote_byte_days_per_day=%.0f extra_one_time_byte_days=%.0f break_even_days=%v", remoteRatio, writePrice, daily, extra, days)
		}
	}
}
