package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type lr338Seed struct {
	key, filepath string
	version       int
}

func groupGraph338(t *testing.T, s *Store) (string, int) {
	t.Helper()
	records, e := s.authFiles()
	mustOK(t, e)
	slices.SortFunc(records, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	h := sha256.New()
	deltas := 0
	for _, sha := range records {
		r, e := s.authLoad(sha)
		mustOK(t, e)
		if r == nil {
			t.Fatal("auth record disappeared")
		}
		if r.Form == authFormDelta {
			deltas++
		}
		p, known, e := s.agLoadRecord(sha)
		mustOK(t, e)
		if !known {
			p, e = os.ReadFile(s.authPath(sha))
			mustOK(t, e)
		}
		d := sha256.Sum256(p)
		h.Write(sha[:])
		h.Write(d[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), deltas
}

func groupBytes338(t *testing.T, dir string) (int64, int64, int) {
	t.Helper()
	var permanent, disposable int64
	files := 0
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		blocks := info.Sys().(*syscall.Stat_t).Blocks * 512
		if rel == rgPlanCacheDir || strings.HasPrefix(rel, rgPlanCacheDir+string(filepath.Separator)) {
			disposable += blocks
		} else {
			permanent += blocks
			if !d.IsDir() {
				files++
			}
		}
		return nil
	})
	mustOK(t, e)
	return permanent, disposable, files
}

func groupSigned338(t *testing.T, dir string, hist map[string][][]byte, keys []string) (time.Duration, time.Duration) {
	t.Helper()
	var times []time.Duration
	for i := range 18 {
		key := keys[(i*13)%len(keys)]
		want := hist[key][len(hist[key])-1]
		n := min(len(want), 4096)
		lo := (i * 314159) % (len(want) - n + 1)
		s, e := OpenStore(dir)
		mustOK(t, e)
		h, signer := newTestServerAndSignerFor(t, s)
		httpd := httptest.NewServer(h)
		path := (&url.URL{Path: "/b/" + key}).EscapedPath()
		req := mustSignedRequest(t, signer, http.MethodGet, httpd.URL+path, nil)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", lo, lo+n-1))
		start := time.Now()
		resp, e := httpd.Client().Do(req)
		mustOK(t, e)
		got, e := io.ReadAll(resp.Body)
		mustOK(t, e)
		mustOK(t, resp.Body.Close())
		times = append(times, time.Since(start))
		httpd.Close()
		mustOK(t, s.Close())
		if resp.StatusCode != 206 || !bytes.Equal(got, want[lo:lo+n]) {
			t.Fatalf("signed range mismatch on %s: %d", key, resp.StatusCode)
		}
	}
	slices.Sort(times)
	return times[len(times)/2], times[(len(times)*95+99)/100-1]
}

func TestLR338GroupsSignedAfterPrune(t *testing.T) {
	manifest := os.Getenv("LR338_MANIFEST")
	if manifest == "" {
		t.Skip("need pinned registry corpus")
	}
	mode := os.Getenv("LR338_MODE")
	if mode != "replan" && mode != "read" && mode != "survivor" && mode != "both" {
		t.Fatal("explicit lane needed")
	}
	old := agWanted
	agWanted = true
	defer func() { agWanted = old }()
	body, e := os.ReadFile(manifest)
	mustOK(t, e)
	var rows []lr338Seed
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		f := strings.Split(line, "\t")
		v, e := strconv.Atoi(f[1])
		mustOK(t, e)
		rows = append(rows, lr338Seed{f[0], f[5], v})
	}
	slices.SortStableFunc(rows, func(a, b lr338Seed) int { return a.version - b.version })
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, true, true)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	history := map[string][][]byte{}
	versions := 0
	for _, r := range rows {
		b, e := os.ReadFile(r.filepath)
		mustOK(t, e)
		past := history[r.key]
		if len(past) > 0 && bytes.Equal(b, past[len(past)-1]) {
			continue
		}
		_, e = s.PutObject("b", r.key, b, "application/octet-stream", nil)
		mustOK(t, e)
		history[r.key] = append(past, b)
		versions++
	}
	pol := defaultServeOptimizePolicy()
	pol.Profile, pol.MaxDepth, pol.MaxBases, pol.Candidates, pol.MinSaving = "archive", 4, 4, 8, 0.02
	if mode == "read" || mode == "both" {
		pol.ReadWeight, pol.WholeWeight = 20, 1
	}
	if mode == "survivor" || mode == "both" {
		pol.SurvivorWeight, pol.SurvivorKeep = 1, 0
	}

	startOpt := time.Now()
	rep, e := s.AuthorityOptimize(t.Context(), pol)
	optNS := time.Since(startOpt).Nanoseconds()
	mustOK(t, e)
	if rep.Failed != 0 {
		t.Fatal("partial optimizer apply")
	}
	for range 2 {
		_, e = s.maintainOnline(t.Context(), defaultMaintOptions())
		mustOK(t, e)
	}
	mustOK(t, s.Close())
	_, e = tierInit(dir, tierCold)
	mustOK(t, e)
	for _, scope := range []string{"current", "history"} {
		_, e = tierPolicySet(dir, tierPolicyRule{Scope: scope, Tier: "cold"})
		mustOK(t, e)
	}
	_, e = tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: defaultPackTargetBytes, Compress: true})
	mustOK(t, e)
	s, e = OpenStore(dir)
	mustOK(t, e)
	before, baseCount := groupGraph338(t, s)
	moved := 0
	if mode == "layout" {
		mustOK(t, s.ensureAuthFormat())
		mustOK(t, s.ensureFeature(agFeature))
		ar, e := s.agCompact(true)
		mustOK(t, e)
		moved = ar.Regrouped
	}
	selected, delta := groupGraph338(t, s)
	if selected != before || delta != baseCount {
		t.Fatal("layout changed native graph or record bytes")
	}
	mustOK(t, s.Close())
	keys := make([]string, 0, len(history))
	for k := range history {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	total, disp, fileCount := groupBytes338(t, dir)
	pre50, pre95 := groupSigned338(t, dir, history, keys)
	s, e = OpenStore(dir)
	mustOK(t, e)
	for _, key := range keys {
		want := history[key]
		_, got, e := s.GetObject("b", key)
		mustOK(t, e)
		if !bytes.Equal(got, want[len(want)-1]) {
			t.Fatal("bad current")
		}
		old, _, e := s.ListVersions("b", key)
		mustOK(t, e)
		if len(old) != len(want)-1 {
			t.Fatal("bad historical count")
		}
		for i, v := range old {
			man, e := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			mustOK(t, e)
			got, e := s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			mustOK(t, e)
			if !bytes.Equal(got, want[i]) {
				t.Fatal("bad history")
			}
		}
	}
	proof, e := s.Verify(true)
	mustOK(t, e)
	if !proof.OK() {
		t.Fatalf("pre proof %+v", proof.Issues)
	}
	mustOK(t, s.Close())
	var none int
	pr, e := pruneHistoryStore(dir, historyPruneOptions{Bucket: "b", KeepLast: &none}, true)
	mustOK(t, e)
	if pr.VersionsPruned != versions-len(keys) {
		t.Fatalf("pruned %d, want %d", pr.VersionsPruned, versions-len(keys))
	}
	pack, e := repackStore(dir, repackOptions{Tier: "cold", TargetBytes: defaultPackTargetBytes, MaxLivePercent: 99, Compress: true})
	mustOK(t, e)
	s, e = OpenStore(dir)
	mustOK(t, e)
	proof, e = s.Verify(true)
	mustOK(t, e)
	if !proof.OK() {
		t.Fatalf("post proof %+v", proof.Issues)
	}
	for _, key := range keys {
		_, got, e := s.GetObject("b", key)
		mustOK(t, e)
		if want := history[key][len(history[key])-1]; !bytes.Equal(got, want) {
			t.Fatal("bad surviving payload")
		}
		old, _, e := s.ListVersions("b", key)
		mustOK(t, e)
		if len(old) != 0 {
			t.Fatal("pruned history remains")
		}
	}
	_, remainingDeltas := groupGraph338(t, s)
	mustOK(t, s.Close())
	post, postDisp, postFiles := groupBytes338(t, dir)
	post50, post95 := groupSigned338(t, dir, history, keys)
	t.Logf("LR338 mode=%s optimize_ns=%d keys=%d versions=%d deltas=%d graph=%s moved=%d before=%d disposable=%d files=%d signed50us=%d signed95us=%d pruned=%d pack_writes=%d survivors_delta=%d after=%d disposable_after=%d files_after=%d post50us=%d post95us=%d exact=true", mode, optNS, len(keys), versions, delta, selected, moved, total, disp, fileCount, pre50.Microseconds(), pre95.Microseconds(), pr.VersionsPruned, pack.PacksWritten, remainingDeltas, post, postDisp, postFiles, post50.Microseconds(), post95.Microseconds())
}
