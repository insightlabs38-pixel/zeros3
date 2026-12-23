package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

type r137Origin struct {
	h                                http.Handler
	delay, active, peak, gets, heads atomic.Int64
}

func (o *r137Origin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		if r.Method == http.MethodGet {
			o.gets.Add(1)
		} else {
			o.heads.Add(1)
		}
		a := o.active.Add(1)
		defer o.active.Add(-1)
		for old := o.peak.Load(); a > old && !o.peak.CompareAndSwap(old, a); old = o.peak.Load() {
		}
		if n := o.delay.Load(); n > 0 {
			time.Sleep(time.Duration(n))
		}
	}
	o.h.ServeHTTP(w, r)
}

type r137Obj struct {
	key  string
	data []byte
}

func r137Read(t *testing.T, s *Store, o r137Obj, off, n int64) {
	t.Helper()
	obj, e := s.lookupObject("b", o.key)
	if e != nil {
		t.Fatal(e)
	}
	sm, e := s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(sm, byteRange{off, off + n - 1}, false)
	defer r.close()
	h := sha256.New()
	var got int64
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		h.Write(p)
		got += int64(len(p))
	}
	want := sha256.Sum256(o.data[off : off+n])
	if got != n || !bytes.Equal(h.Sum(nil), want[:]) {
		t.Fatal("exact authenticated served bytes")
	}
}
func r137Store(t *testing.T, root, endpoint, mode string, objs []r137Obj, o *r137Origin) {
	t.Helper()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, obj := range objs {
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(obj.data), true, ingestOptions{size: int64(len(obj.data)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", obj.key, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if mode != "plain" {
		if e = s.ensureFeature(agFeature); e != nil {
			t.Fatal(e)
		}
		pol := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, MaxDepth: 2, MaxBases: 1, Candidates: 4, Workers: 2, MinSaving: .01}, Profile: "hot", Algorithm: "global"}
		r, e := s.AuthorityOptimize(t.Context(), pol)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("mode=%s planned=%d applied=%d modeled=%+v", mode, r.Planned.Bytes, r.Applied, r.Planned)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	heat93Verify(t, s)
	for _, z := range objs {
		id := sha256.Sum256(z.data)
		r, e := s.authLoad(id)
		if e != nil {
			t.Fatal(e)
		}
		form := byte(0)
		if r != nil {
			form = r.Form
		}
		t.Logf("mode=%s key=%s native_form=%d", mode, z.key, form)
	}
	if e = s.prepareTier(tierCold); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: endpoint, Bucket: "remote-packs", Prefix: "r137/" + mode, Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierPolicySet(dir, tierPolicyRule{Scope: "current", Tier: "cold"}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 1 << 20, Compress: true}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	report, e := s.remoteOffload(opt)
	if e != nil {
		t.Fatal(e)
	}
	if report.Packs < 1 || report.VerifyBytes != report.ObjectBytes {
		t.Fatalf("native remote exact offload %+v", report)
	}
	t.Logf("mode=%s offload_packs=%d objects=%d bytes=%d verified=%d", mode, report.Packs, report.Objects, report.ObjectBytes, report.VerifyBytes)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	for _, delay := range []time.Duration{0, 20 * time.Millisecond} {
		o.delay.Store(int64(delay))
		for _, obj := range objs {
			for _, n := range []int64{4096, int64(len(obj.data))} {
				closeRemoteStore(dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				s.SetWindowCache(0)
				rs, e := remoteStoreFor(dir)
				if e != nil {
					t.Fatal(e)
				}
				before := rs.snapshot()
				o.peak.Store(0)
				og, oh := o.gets.Load(), o.heads.Load()
				off := int64(0)
				if n == 4096 {
					off = int64(len(obj.data)) / 2
				}
				at, cpu := time.Now(), heat93CPU()
				r137Read(t, s, obj, off, n)
				wall, used := time.Since(at), heat93CPU()-cpu
				rs.fills.settle()
				after := remoteStatsDelta(rs.snapshot(), before)
				t.Logf("mode=%s delay=%s key=%s read=%d wall=%s CPU=%s gets=%d head=%d GETbytes=%d originGET=%d originHEAD=%d peak_inflight=%d", mode, delay, obj.key, n, wall, used, after.Gets, after.Heads, after.GetBytes, o.gets.Load()-og, o.heads.Load()-oh, o.peak.Load())
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
	o.delay.Store(0)
	closeRemoteStore(dir)
}
func r137Panel(t *testing.T, root string, objs []r137Obj) {
	oldDisk, oldSegments := remoteDiskCacheBytes, smallObjectSegments
	remoteDiskCacheBytes = 0
	smallObjectSegments = false
	defer func() { remoteDiskCacheBytes, smallObjectSegments = oldDisk, oldSegments }()
	backend, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer backend.Close()
	if e = backend.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "LOCALTESTONLY137KEY1", SecretAccessKey: "LOCALTESTONLY137SecretForOwnedLoopback"}
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	o := &r137Origin{h: NewServer(backend, creds, "us-east-1")}
	srv := httptest.NewServer(o)
	defer srv.Close()
	// A deliberately coarse heuristic experiment, not a remote model
	// calibration: all target packs will be remote on this test. Native
	// record costs see only an estimated 3-way fetch overlap; second arm
	// charges one extra RTT for resolved dependency node as a rough proxy.
	saved := rgDefaultModel
	defer func() { rgDefaultModel = saved }()
	for _, mode := range []string{"record-proxy", "depth-record-proxy"} {
		t.Run(mode, func(t *testing.T) {
			rgDefaultModel = saved
			rgDefaultModel.Rec += 20000.0 / 3
			rgDefaultModel.RecB += 20000.0 / 3
			rgDefaultModel.WRec += 20000.0 / 3
			rgDefaultModel.Whole.Rec += 20000.0 / 3
			if mode == "depth-record-proxy" {
				rgDefaultModel.Node += 20000
			}
			t.Logf("ablation model=%+v", rgDefaultModel)
			r137Store(t, root, srv.URL, mode, objs, o)
		})
	}
}

func TestBacklogRemote142(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var objs []r137Obj
	for i, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		p, e := os.ReadFile(filepath.Join(root, "wholetrace47", "corpus", id+".go.txt"))
		if e != nil {
			t.Fatal(e)
		}
		objs = append(objs, r137Obj{fmt.Sprintf("family/v%d", i), p[:2<<20]})
	}

	r137Panel(t, root, objs)
}

func TestBacklogRemote142ELF(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	var objs []r137Obj
	for i, id := range []string{"f6020da0439d4ae0cfb017bd66b943afba88cefd", "410606201f1b97f87b007ecedd0cd6629031b185", "6a8f18084021014b79f5b379c56c77554baa746e"} {
		p, e := os.ReadFile(filepath.Join(root, "exe71", id, "zeros3"))
		if e != nil || len(p) < 3<<20 {
			t.Fatal(e)
		}
		objs = append(objs, r137Obj{fmt.Sprintf("binary/v%d", i), p[1<<20 : 3<<20]})
	}
	r137Panel(t, root, objs)
}
