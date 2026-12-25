package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBacklogCumulus343(t *testing.T) {
	for _, pct := range []int{25, 50, 75} {
		t.Run(fmt.Sprint(pct), func(t *testing.T) { cumulus343Panel(t, pct) })
	}
}
func cumulus343Panel(t *testing.T, pct int) {
	refill := pct > 0
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 5<<20 {
		t.Fatal(e)
	}
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	if e = dst.CreateBucket("remote-packs"); e != nil {
		t.Fatal(e)
	}
	// Isolated, owned loopback endpoint; no real cloud account or credentials.
	creds := Credentials{AccessKeyID: "AKIAZEROLOCAL343TEST", SecretAccessKey: "ZeroS3LocalOnly343FixtureTesting"}
	handler := NewServer(dst, creds, "us-east-1")
	var getN, getBytes, putN, putBytes atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload := !strings.Contains(r.URL.Path, "/meta/") && !strings.HasSuffix(r.URL.Path, "/remote-packs")
		if r.Method == http.MethodGet && payload {
			getN.Add(1)
			handler.ServeHTTP(cold291Writer{w, &getBytes}, r)
			return
		}
		if r.Method == http.MethodPut && payload {
			putN.Add(1)
			if r.ContentLength > 0 {
				putBytes.Add(r.ContentLength)
			}
		}
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", creds.AccessKeyID)
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", creds.SecretAccessKey)
	oldDisk := remoteDiskCacheBytes
	remoteDiskCacheBytes = 0
	defer func() { remoteDiskCacheBytes = oldDisk }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	var bodies [][]byte
	for i := 0; i < 32; i++ {
		p := bytes.Clone(raw[(1<<20)+i*(128<<10) : (1<<20)+(i+1)*(128<<10)])
		bodies = append(bodies, p)
		if _, e = seal199Put(s, "b", fmt.Sprintf("k/%03d", i), p, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if e = RemoteInit(dir, remoteConfig{Endpoint: ts.URL, Bucket: "remote-packs", Region: "us-east-1"}); e != nil {
		t.Fatal(e)
	}
	if _, e = RemoteManage(dir, RemoteManageOptions{Init: true, ConfirmNoCopies: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true}); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, ConsolidateBelow: 8 << 20, ConsolidateMin: 2}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	opt.BundleBelow = 0
	of, e := s.remoteOffload(opt)
	if e != nil || of.Packs == 0 {
		t.Fatal("initial offload", e, of.Packs)
	}
	initial := clean337Inventory(t, dir)
	if len(initial) == 0 {
		t.Fatal("no physical payload")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	artifact := filepath.Join(t.TempDir(), "captured")
	backup, e := RemoteBackupCreate(dir, RemoteBackupOptions{Dest: artifact})
	if e != nil {
		t.Fatal("managed backup", e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 32; i += 2 {
		if e = s.DeleteObject("b", fmt.Sprintf("k/%03d", i)); e != nil {
			t.Fatal(e)
		}
	}
	keep := 0
	prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	if e != nil || len(prune.Versions) != 16 {
		t.Fatal("exact deleted roots", e, len(prune.Versions))
	}
	if e = s.ApplyHistoryPrune(&prune); e != nil {
		t.Fatal(e)
	}
	rr, e := s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() {
		t.Fatal("native mark", e)
	}
	var partly int
	for _, u := range s.packUsagesLive(rr.liveSet()) {
		if u.tier == tierCold && u.partiallyDead() {
			partly++
			t.Logf("native partial pack size=%d live=%d dead=%d utilization=%.5f", u.Size, u.LiveBytes, u.DeadBytes, u.Utilization)
		}
	}
	if partly == 0 {
		t.Fatal("fixture failed to create a partly live cold pack")
	}
	c, e := s.remoteCollect(0, true)
	if e != nil || len(c.Deleted) != 0 {
		t.Fatal("collect while existing stub live", e, c.Deleted)
	}
	var refillBytes, refillGET, refillPayload int64
	var refillWall time.Duration
	if refill {
		g0, b0 := getN.Load(), getBytes.Load()
		atRefill := time.Now()
		data := map[[32]byte][]byte{}
		var batch []compactCandidate
		// All payload bytes are the actual local source bytes already
		// available to the hypothetical re-upload; verify each against the
		// native current manifest rather than reading old remote data.
		for i := 1; i < 32 && (i-1)/2 < 16*pct/100; i += 2 {
			_, ent, e := s.ListVersions("b", fmt.Sprintf("k/%03d", i))
			if e != nil || ent == nil {
				t.Fatal("refill native current", i, e)
			}
			man, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			var off int64
			for _, c := range man.Chunks {
				sum, e := decodeHexSHA256(c.SHA256)
				if e != nil || c.Length < 0 || off+c.Length > int64(len(bodies[i])) {
					t.Fatal("native refill geometry", e)
				}
				p := bodies[i][off : off+c.Length]
				off += c.Length
				if sha256.Sum256(p) != sum {
					t.Fatal("native refill identity")
				}
				if data[sum] == nil {
					data[sum] = bytes.Clone(p)
					batch = append(batch, compactCandidate{sum: sum, size: int64(len(p))})
				}
			}
			if off != int64(len(bodies[i])) {
				t.Fatal("whole refill geometry")
			}
		}
		read := func(k [32]byte) ([]byte, error) {
			p, ok := data[k]
			if !ok {
				return nil, fmt.Errorf("unknown local source")
			}
			return p, nil
		}
		p, entries, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
		if e != nil {
			t.Fatal("same-tier local replacement", e)
		}
		info, e := s.publishPack(tierCold, p, entries)
		if e != nil {
			t.Fatal("verified local clone publication", e)
		}
		refillBytes = info.size
		refillGET = getN.Load() - g0
		refillPayload = getBytes.Load() - b0
		refillWall = time.Since(atRefill)
		t.Logf("refill_local_pack_bytes=%d already_available_unique_records=%d metadata_gets=%d metadata_response_bytes=%d", refillBytes, len(batch), refillGET, refillPayload)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	// Both dry-runs price the actual native live graph; higher threshold is
	// a comparison arm, not a recommended production default.
	for _, pct := range []int{40, 60, 90} {
		r, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: pct, DryRun: true, Compress: true})
		if e != nil {
			t.Fatal("native screening", e)
		}
		t.Logf("dry_threshold=%d selected=%d fully_dead=%d", pct, r.PacksSelected, r.PacksFullyDead)
	}
	g0, b0, p0, pb0 := getN.Load(), getBytes.Load(), putN.Load(), putBytes.Load()
	at := time.Now()
	rp, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: 8 << 20, MaxLivePercent: 90, Compress: true})
	if e != nil || (!refill && rp.PacksRewritten == 0) {
		t.Fatal("native cold cleaning", e, rp.PacksRewritten)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if of, e = s.remoteOffload(opt); e != nil || (!refill && of.Packs == 0) {
		t.Fatal("replacement offload", e, of.Packs)
	}
	costWall := time.Since(at)
	costGets, costBytes, costPuts, costPutBytes := getN.Load()-g0, getBytes.Load()-b0, putN.Load()-p0, putBytes.Load()-pb0
	both := clean337Inventory(t, dir)
	c, e = s.remoteCollect(0, true)
	if e != nil {
		t.Fatal(e)
	}
	retained := clean337Inventory(t, dir)
	for k, n := range initial {
		if retained[k] != n {
			t.Fatal("protected backup object removed", k)
		}
	}
	if !refill && c.KeptProtected == 0 {
		t.Fatal("backup did not protect retired source", c)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = RemoteBackupVerify(artifact, true); e != nil {
		t.Fatal("protected backup exact remote proof", e)
	}
	if _, e = RemoteBackupRelease(dir, backup.Backup, true); e != nil {
		t.Fatal("known local test backup release", e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	c, e = s.remoteCollect(0, true)
	if e != nil || (!refill && len(c.Deleted) == 0) {
		t.Fatal("native retirement after release", e, c)
	}
	final := clean337Inventory(t, dir)
	if !refill && clean337Total(final) >= clean337Total(initial) {
		t.Fatal("physical remote storage not reduced", clean337Total(final), clean337Total(initial))
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	closeRemoteStore(dir)
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i, p := range bodies {
		if i%2 == 0 {
			continue
		}
		ent, m, e := s.headServed("b", fmt.Sprintf("k/%03d", i))
		if e != nil || ent.size != int64(len(p)) {
			t.Fatal(e)
		}
		got, e := s.readServedRange(m, 0, ent.size)
		if e != nil || !bytes.Equal(got, p) {
			t.Fatal("exact reopened remote read", i, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep native proof", e, v.Issues)
	}
	t.Logf("refill_pct=%d refill_wall=%s refill=%v refill_local_bytes=%d refill_gets=%d refill_response=%d old_objects=%d old_bytes=%d peak_objects=%d peak_bytes=%d protected_bytes=%d final_objects=%d final_bytes=%d physical_reclaimed=%d rewritten=%d replacement_bytes_written=%d clean_gets=%d clean_get_response_bytes=%d clean_puts=%d clean_put_content_lengths=%d clean_wall=%s deleted=%d", pct, refillWall, refill, refillBytes, refillGET, refillPayload, len(initial), clean337Total(initial), len(both), clean337Total(both), clean337Total(retained), len(final), clean337Total(final), clean337Total(initial)-clean337Total(final), rp.PacksRewritten, rp.BytesWritten, costGets, costBytes, costPuts, costPutBytes, costWall, len(c.Deleted))
}
