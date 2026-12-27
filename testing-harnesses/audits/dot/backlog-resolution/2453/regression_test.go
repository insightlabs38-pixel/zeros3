package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogFreshMemoIdentity2453(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	switch os.Getenv("ZS_MEMO_CHILD_2453") {
	case "cli":
		runAuthority([]string{"optimize", "-store", os.Getenv("ZS_MEMO_STORE_2453"), "-apply", "-reuse-analysis", "-no-delta", "-algorithm", "current", "-profile", "archive", "-workers", "2"})
		os.Exit(0)
	case "hash":
		start := time.Now()
		sum, e := rgExecSum()
		must(e)
		first := time.Since(start)
		start = time.Now()
		again, e := rgExecSum()
		must(e)
		cached := time.Since(start)
		if sum != again {
			t.Fatal("executable identity")
		}
		must(json.NewEncoder(os.Stdout).Encode(struct {
			SHA           [32]byte
			First, Cached time.Duration
		}{sum, first, cached}))
		os.Exit(0)
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	exe, e := os.Executable()
	must(e)
	fi, e := os.Stat(exe)
	must(e)
	var digest [32]byte
	for i := range 4 {
		cmd := exec.Command(exe, "-test.run", "^TestBacklogFreshMemoIdentity2453$")
		cmd.Env = append(os.Environ(), "ZS_MEMO_CHILD_2453=hash")
		start := time.Now()
		b, e := cmd.Output()
		must(e)
		wall := time.Since(start)
		var h struct {
			SHA           [32]byte
			First, Cached time.Duration
		}
		must(json.Unmarshal(b, &h))
		if i == 0 {
			digest = h.SHA
		} else if h.SHA != digest {
			t.Fatal("fresh process executable digest changed")
		}
		t.Logf("fresh_process=%d actual_test_cli_executable_bytes=%d executable_sha=%x first_complete_hash=%s warm_once=%s process_wall=%s", i, fi.Size(), digest, h.First, h.Cached, wall)
	}
	for _, n := range []int{32, 512} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		must(e)
		must(s.CreateBucket("memo"))
		for i := range n {
			at := (i * 8191) % (len(raw) - 16384)
			_, e = s.PutObject("memo", fmt.Sprintf("key-%04d", i), raw[at:at+16384], "", nil)
			must(e)
		}
		s.sealSegments()
		must(s.Close())
		call := func(label string) OptimizeReport {
			cmd := exec.Command(exe, "-test.run", "^TestBacklogFreshMemoIdentity2453$")
			cmd.Env = append(os.Environ(), "ZS_MEMO_CHILD_2453=cli", "ZS_MEMO_STORE_2453="+dir, "ZEROS3_PLAN_CACHE=off")
			start := time.Now()
			out, e := cmd.Output()
			if e != nil {
				t.Fatal("actual CLI", e, string(out))
			}
			wall := time.Since(start)
			var r OptimizeReport
			must(json.Unmarshal(out, &r))
			if r.Failed != 0 || r.Applied != 0 || len(r.Changes) != 0 {
				t.Fatal("no-change CLI fixture", r.Failed, r.Applied, r.Changes)
			}
			t.Logf("objects=%d stage=%s actual_cli_reused=%v reported_seconds=%.6f process_wall=%s", n, label, r.AnalysisReused, r.Seconds, wall)
			return r
		}
		first := call("first")
		if first.AnalysisReused {
			t.Fatal("unexpected initial memo hit")
		}
		if _, e = os.Stat(filepath.Join(dir, "tmp", authorityMemo)); e != nil {
			t.Fatal("actual memo not published", e)
		}
		hits := 0
		for i := range 3 {
			r := call(fmt.Sprintf("fresh-repeat-%d", i))
			if r.AnalysisReused {
				hits++
			}
			if r.Current.Bytes != first.Current.Bytes || r.Planned.Bytes != first.Planned.Bytes {
				t.Fatal("memo values differ")
			}
		}
		if hits != 3 {
			t.Fatal("fresh CLI expected exact memo hits", hits)
		}
		s, e = OpenStore(dir)
		must(e)
		_, e = s.PutObject("memo", "new", raw[:16384], "", nil)
		must(e)
		s.sealSegments()
		must(s.Close())
		if r := call("actual-root-change"); r.AnalysisReused {
			t.Fatal("changed state reused stale analysis")
		}
		if r := call("fresh-after-change"); !r.AnalysisReused {
			t.Fatal("new actual memo did not hit")
		}
		s, e = OpenStore(dir)
		must(e)
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		must(s.Close())
	}
}
