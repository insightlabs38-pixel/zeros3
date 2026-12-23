package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type heat93Object struct {
	key       string
	raw       []byte
	sha       [32]byte
	canonical bool
}
type heat93Cost struct {
	extra                   int64
	rewrite, plain, archive time.Duration
	form                    byte
}
type heat93Event struct {
	epoch, i           int
	cpu                time.Duration
	hits, misses, kept int64
	replayNS           int64
}

func heat93CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}
func heat93Allocation(dir string) (int64, int64, error) {
	var logical, physical int64
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		logical += fi.Size()
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			physical += st.Blocks * 512
		}
		return nil
	})
	return logical, physical, e
}
func heat93Source(t *testing.T, root string) []heat93Object {
	names := []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"}
	var out []heat93Object
	for i, n := range names {
		b, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus", n+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		var z bytes.Buffer
		w, e := gzip.NewWriterLevel(&z, gzip.BestCompression)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(b); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		p := bytes.Clone(z.Bytes())
		out = append(out, heat93Object{key: fmt.Sprintf("versions/%02d.gz", i), raw: p, sha: sha256.Sum256(p)})
	}
	return out
}
func heat93Verify(t *testing.T, s *Store) {
	t.Helper()
	r, e := s.Verify(true)
	if e != nil || !r.OK() {
		t.Fatal("native deep verify", e, r.Issues)
	}
}
func heat93Direct(t *testing.T, s *Store, o heat93Object) time.Duration {
	t.Helper()
	obj, e := s.lookupObject("b", o.key)
	if e != nil {
		t.Fatal(e)
	}
	m, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	var costs []time.Duration
	for range 3 {
		at, cpu := time.Now(), heat93CPU()
		r := s.openBodyReaderFor(m, byteRange{0, int64(len(o.raw)) - 1}, false)
		h := sha256.New()
		var n int
		for {
			b, e := r.next()
			if e != nil {
				if e == io.EOF {
					break
				}
				r.close()
				t.Fatal(e)
			}
			h.Write(b)
			n += len(b)
		}
		r.close()
		used := heat93CPU() - cpu
		if n != len(o.raw) || !bytes.Equal(h.Sum(nil), o.sha[:]) {
			t.Fatal("native whole exactness", o.key)
		}
		costs = append(costs, used)
		t.Logf("direct key=%s bytes=%d wall=%s cpu=%s", o.key, n, time.Since(at), used)
	}
	slices.Sort(costs)
	return costs[1]
}
func heat93Trace(t *testing.T, s *Store, objs []heat93Object, budget int64, label string) []heat93Event {
	t.Helper()
	s.SetWindowCache(budget)
	defer s.SetWindowCache(0)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
	var out []heat93Event
	// Controlled hot-set shift. The actual workload is signed loopback GET;
	// access order is fixed, not a claim about real deployment demand.
	for epoch := 0; epoch < 8; epoch++ {
		hot := 0
		if epoch >= 4 {
			hot = len(objs) - 1
		}
		var order []int
		for j := 0; j < 3; j++ {
			order = append(order, hot)
		}
		if epoch%2 == 0 {
			order = append(order, (hot+1)%len(objs))
		}
		for _, i := range order {
			before := s.WindowCacheStats()
			at, cpu := time.Now(), heat93CPU()
			resp, body, e := cfg.signAndDo(context.Background(), http.MethodGet, "/b/"+objs[i].key, nil, nil)
			used := heat93CPU() - cpu
			if e != nil || resp.StatusCode != 200 || sha256.Sum256(body) != objs[i].sha || !bytes.Equal(body, objs[i].raw) {
				t.Fatal("signed exact body", label, epoch, i, e)
			}
			after := s.WindowCacheStats()
			out = append(out, heat93Event{epoch: epoch, i: i, cpu: used, hits: after.Hits - before.Hits + after.SpanHits - before.SpanHits, misses: after.Misses - before.Misses + after.SpanMisses - before.SpanMisses, kept: after.SpanKept - before.SpanKept, replayNS: after.DecodeNS - before.DecodeNS})
			t.Logf("trace=%s budget=%d epoch=%d object=%d wall=%s cpu=%s hits=%d misses=%d spans_kept=%d decoded_ns=%d", label, budget, epoch, i, time.Since(at), used, after.Hits-before.Hits+after.SpanHits-before.SpanHits, after.Misses-before.Misses+after.SpanMisses-before.SpanMisses, after.SpanKept-before.SpanKept, after.DecodeNS-before.DecodeNS)
		}
	}
	return out
}
func heat93Policy(t *testing.T, archive, plain []heat93Event, cost []heat93Cost, mode string) {
	t.Helper()
	if len(archive) != len(plain) {
		t.Fatal("trace pairing")
	}
	for _, price := range []int64{1024, 4096, 16384} {
		var rawScore, pinAllScore, adaptive int64
		var counts = make([]int64, len(cost))
		var hotStreak = make([]int, len(cost))
		var pinned = make([]bool, len(cost))
		var admitted []int
		deltaCPU := make([]time.Duration, len(cost))
		for i, c := range cost {
			deltaCPU[i] = max(0, c.archive-c.plain)
		}
		for epoch := 0; epoch < 8; epoch++ {
			// Prior epochs only; admission follows two consecutive above-threshold decisions.
			// More than one epoch ahead is modelled as a paid 4-epoch holding period.
			for i, c := range cost {
				if pinned[i] {
					continue
				}
				benefit := 4 * counts[i] * int64(deltaCPU[i].Microseconds()) * price / 1000
				expense := max(0, c.extra) + int64(c.rewrite.Microseconds())*price/1000
				if benefit > expense && deltaCPU[i] > 0 {
					hotStreak[i]++
				} else {
					hotStreak[i] = 0
				}
				if hotStreak[i] >= 2 {
					pinned[i] = true
					admitted = append(admitted, i)
					adaptive += int64(c.rewrite.Microseconds()) * price / 1000
				}
			}
			// Pay for the additional occupied storage in every epoch once materialized.
			for i, c := range cost {
				pinAllScore += max(0, c.extra) / 4
				if pinned[i] {
					adaptive += max(0, c.extra) / 4
				}
			}
			var observed = make([]int64, len(cost))
			for j, a := range archive {
				if a.epoch != epoch {
					continue
				}
				p := plain[j]
				if p.i != a.i || p.epoch != a.epoch {
					t.Fatal("trace mismatch")
				}
				rawScore += int64(a.cpu.Microseconds()) * price / 1000
				pinAllScore += int64(p.cpu.Microseconds()) * price / 1000
				if pinned[a.i] {
					adaptive += int64(p.cpu.Microseconds()) * price / 1000
				} else {
					adaptive += int64(a.cpu.Microseconds()) * price / 1000
				}
				// Count demand only when there is observed extra replay work. The exact
				// one-read threshold is deliberately explicit, not a production rule.
				if mode == "requests" || (a.hits == 0 && a.cpu > cost[a.i].plain+deltaCPU[a.i]/2) {
					observed[a.i]++
				}
			}
			for i := range counts {
				counts[i] = min(65535, counts[i]*3/4+observed[i])
			}
		}
		for _, c := range cost {
			pinAllScore += int64(c.rewrite.Microseconds()) * price / 1000
		}
		t.Logf("policy mode=%s bytes_per_ms=%d archive_score=%d all_materialized_score=%d adaptive_score=%d admitted=%v", mode, price, rawScore, pinAllScore, adaptive, admitted)
	}
}
func TestBacklogHeat93(t *testing.T) {
	root := os.Getenv("ZEROS3_HEAT93_ROOT")
	objs := heat93Source(t, root)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	for _, o := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(o.raw), true, ingestOptions{size: int64(len(o.raw)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", o.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	opt := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	_, e = s.AuthorityOptimize(t.Context(), opt)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	cost := make([]heat93Cost, len(objs))
	for i, o := range objs {
		r, e := s.authLoad(o.sha)
		if e != nil || r == nil {
			t.Fatal("native body not adopted", o.key, e)
		}
		cost[i].form = r.Form
		objs[i].canonical = r.Form == authFormRep
		t.Logf("object=%s form=%d bytes=%d", o.key, r.Form, len(o.raw))
		cost[i].archive = heat93Direct(t, s, o)
	}
	// Same controlled live traces, cache off and with a realistic byte budget.
	compactCold := heat93Trace(t, s, objs, 0, "archive")
	compactWarm := heat93Trace(t, s, objs, 64<<20, "archive")
	compactTight := heat93Trace(t, s, objs, 2<<20, "archive")
	for i, o := range objs {
		beforeLogical, before, e := heat93Allocation(dir)
		if e != nil {
			t.Fatal(e)
		}
		at, cpu := time.Now(), heat93CPU()
		if e = s.AuthorityRevert(o.sha); e != nil {
			t.Fatal(e)
		}
		rewrite := heat93CPU() - cpu
		// Physical marginal actual settled cost, in this fixed revert order.
		fin, e := s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0)
		if e != nil {
			t.Fatal(e)
		}
		cost[i].rewrite = heat93CPU() - cpu
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		heat93Verify(t, s)
		afterLogical, after, e := heat93Allocation(dir)
		if e != nil {
			t.Fatal(e)
		}
		cost[i].extra = after - before
		cost[i].plain = heat93Direct(t, s, o)
		t.Logf("marginal object=%d old_form=%d bytes=%d allocation=%d->%d delta=%d logical=%d->%d materialize_cpu=%s settled_cpu=%s settled_wall=%s repack_written=%d direct_archive_cpu=%s direct_plain_cpu=%s", i, cost[i].form, len(o.raw), before, after, cost[i].extra, beforeLogical, afterLogical, rewrite, cost[i].rewrite, time.Since(at), fin.Repack.BytesWritten, cost[i].archive, cost[i].plain)
	}
	plainCold := heat93Trace(t, s, objs, 0, "materialized")
	plainWarm := heat93Trace(t, s, objs, 64<<20, "materialized")
	plainTight := heat93Trace(t, s, objs, 2<<20, "materialized")
	heat93Verify(t, s)
	t.Log("cache-off policy")
	for _, mode := range []string{"requests", "expensive-misses"} {
		heat93Policy(t, compactCold, plainCold, cost, mode)
	}
	t.Log("cache-budget policy")
	for _, mode := range []string{"requests", "expensive-misses"} {
		heat93Policy(t, compactWarm, plainWarm, cost, mode)
	}
	t.Log("tight-cache policy")
	for _, mode := range []string{"requests", "expensive-misses"} {
		heat93Policy(t, compactTight, plainTight, cost, mode)
	}
}
