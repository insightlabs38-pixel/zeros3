//go:build df230lab

package main

// Lab of section 16zl3 (DF230): what a follower costs and gives, on loopback servers in one process.
//   go test -tags df230lab -run 'TestDF230Lab' -v -timeout 60m .
// DF230_REPO names a git repository whose last DF230_COMMITS commits are the workload (default: this one, 40).

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type df230Commit struct {
	id    string
	put   map[string][]byte
	gone  []string
	bytes int64
}

// df230History reads the files that each of the last n commits of repo changed, oldest first, after the tree of the
// commit before them.
func df230RepoHistory(t *testing.T, repo string, n int) (base map[string][]byte, commits []df230Commit) {
	git := func(args ...string) []byte {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return out
	}
	ids := strings.Fields(string(git("rev-list", "--first-parent", "--reverse", fmt.Sprintf("HEAD~%d..HEAD", n))))
	first := ids[0] + "^"
	base = map[string][]byte{}
	for _, p := range strings.Split(strings.TrimSpace(string(git("ls-tree", "-r", "--name-only", first))), "\n") {
		if strings.HasPrefix(p, "testing-harnesses/") && !strings.HasPrefix(p, "testing-harnesses/deep-frontier/DF2") {
			continue // the harness tree is large and mostly old evidence; recent reports stay
		}
		base[p] = git("show", first+":"+p)
	}
	prev := first
	for _, id := range ids {
		c := df230Commit{id: id[:9], put: map[string][]byte{}}
		for _, line := range strings.Split(strings.TrimSpace(string(git("diff", "--name-status", "--no-renames", prev, id))), "\n") {
			f := strings.Fields(line)
			if len(f) < 2 || strings.HasPrefix(f[1], "testing-harnesses/") && !strings.HasPrefix(f[1], "testing-harnesses/deep-frontier/DF2") {
				continue
			}
			if f[0] == "D" {
				c.gone = append(c.gone, f[1])
				continue
			}
			b := git("show", id+":"+f[1])
			c.put[f[1]], c.bytes = b, c.bytes+int64(len(b))
		}
		commits, prev = append(commits, c), id
	}
	return base, commits
}

func df230Load(t *testing.T, src *df230Side, bucket string, files map[string][]byte) {
	for _, k := range slices.Sorted(func(yield func(string) bool) {
		for k := range files {
			if !yield(k) {
				return
			}
		}
	}) {
		src.l.want(200, "PUT", "/"+bucket+"/"+k, string(files[k]))
	}
}

func df230Sum(m map[string][]byte) (n int64) {
	for _, b := range m {
		n += int64(len(b))
	}
	return n
}

func pct(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	s := slices.Clone(d)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return s[min(len(s)-1, int(p*float64(len(s))))]
}

// Catch-up: a follower made from the source's state, then commit after commit of a real history, against bringing the
// follower to the source's state again after each (the resync, which is what a follower without a feed would do).
func TestDF230LabCatchup(t *testing.T) {
	repo := df230Or(os.Getenv("DF230_REPO"), ".")
	n, _ := strconv.Atoi(df230Or(os.Getenv("DF230_COMMITS"), "40"))
	base, commits := df230RepoHistory(t, repo, n)
	src, _ := df230Source(t, 0)
	df230Load(t, src, "v", base)
	inc, full := df230Open(t, t.TempDir()), df230Open(t, t.TempDir())
	t0 := time.Now()
	r0 := df230Run(t, src, inc, "v", 0)
	first := time.Since(t0)
	df230Run(t, src, full, "v", 0)
	t.Logf("workload: %s, %d files, %.1f MB at the base; %d commits", repo, len(base), float64(df230Sum(base))/1e6, len(commits))
	t.Logf("first state: %v, %d manifests, %d chunks, %.1f MB of chunks, %.1f MB on the wire", first.Round(time.Millisecond), r0.Manifests, r0.Chunks, float64(r0.Bytes)/1e6, float64(r0.Wire)/1e6)
	var tInc, tFull []time.Duration
	var wInc, wFull, feed, changed int64
	events := 0
	for _, c := range commits {
		for k, b := range c.put {
			src.l.want(200, "PUT", "/v/"+k, string(b))
		}
		for _, k := range c.gone {
			src.l.want(204, "DELETE", "/v/"+k, "")
		}
		changed += c.bytes
		t1 := time.Now()
		r := df230Run(t, src, inc, "v", 0)
		tInc = append(tInc, time.Since(t1))
		wInc, feed, events = wInc+r.Wire, feed+r.Feed, events+r.Events
		fc := &followClient{c: followConfig{Source: src.cfg, Dest: full.cfg, Bucket: "v"}}
		fc.sd, _ = discoverZeroS3Sync(src.cfg)
		fc.dd, _ = discoverZeroS3Sync(full.cfg)
		fc.rt = rootTransferConfig{Source: src.cfg, Dest: full.cfg, Workers: defaultTransferWorkers}
		_, data, err := src.cfg.signAndDoLimit(context.Background(), "GET", zeros3FollowPath+"?bucket=v&state=1", nil, nil, maxBundleDescriptor)
		mustOK(t, err)
		t2 := time.Now()
		if _, err := fc.resync(); err != nil {
			t.Fatal(err)
		}
		tFull = append(tFull, time.Since(t2))
		wFull += int64(len(data))*3 + fc.rep.Wire // the state is read once and sent to the follower twice (ask, then import)
		df230Same(t, "commit "+c.id, src, inc, "v")
		df230Same(t, "commit "+c.id, src, full, "v")
	}
	t.Logf("by the feed: %d events, per commit p50 %v p90 %v max %v; feed %.2f MB, content %.2f MB on the wire",
		events, pct(tInc, .5), pct(tInc, .9), pct(tInc, 1), float64(feed)/1e6, float64(wInc)/1e6)
	t.Logf("by the state: per commit p50 %v p90 %v max %v; %.2f MB (states and content)", pct(tFull, .5), pct(tFull, .9), pct(tFull, 1), float64(wFull)/1e6)
	t.Logf("changed files' bytes, as written: %.2f MB", float64(changed)/1e6)
}

func df230Or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Lag and reads: a writer at full speed, a follower that follows, readers that need each acknowledged write (read index)
// and readers that take any generation; reads at the follower and at the source.
func TestDF230LabReads(t *testing.T) {
	src, _ := df230Source(t, 0)
	dst := df230Open(t, t.TempDir())
	for i := range 200 {
		src.l.want(200, "PUT", fmt.Sprintf("/v/o%03d", i), strings.Repeat("x", 1024))
	}
	df230Run(t, src, dst, "v", 0)
	ctx, stop := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		followRun(ctx, followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v", Follow: true, Wait: time.Second})
	}()
	var lag, plainF, plainS []time.Duration
	for i := range 400 {
		body := fmt.Sprintf("%d %s", i, strings.Repeat("y", 1000))
		src.l.want(200, "PUT", "/v/hot", body)
		st, _ := src.s.ChangesStatus()
		t0 := time.Now()
		w := dst.l.do("GET", "/v/hot", "", followMinHeader, fmt.Sprint(st.Head), followWaitHeader, "20")
		lag = append(lag, time.Since(t0))
		if w.Code != 200 || !strings.HasPrefix(w.Body.String(), fmt.Sprint(i, " ")) {
			t.Fatalf("read index %d: %d", i, w.Code)
		}
		k := fmt.Sprintf("/v/o%03d", i%200)
		t1 := time.Now()
		dst.l.want(200, "GET", k, "")
		plainF = append(plainF, time.Since(t1))
		t2 := time.Now()
		src.l.want(200, "GET", k, "")
		plainS = append(plainS, time.Since(t2))
	}
	stop()
	wg.Wait()
	t.Logf("acknowledged write to a follower read that needs it: p50 %v p90 %v p99 %v max %v", pct(lag, .5), pct(lag, .9), pct(lag, .99), pct(lag, 1))
	t.Logf("plain 1 KiB GET: follower p50 %v p99 %v; source p50 %v p99 %v", pct(plainF, .5), pct(plainF, .99), pct(plainS, .5), pct(plainS, .99))
	// The source goes away: stale reads go on at the generation the follower has; latest is refused, not served old.
	src.ts.Close()
	ok, refused := 0, 0
	for i := range 200 {
		if dst.l.do("GET", fmt.Sprintf("/v/o%03d", i), "", followStaleHeader, "3600").Code == 200 {
			ok++
		}
		if _, err := followGet(context.Background(), followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v"}, "hot", "latest", &bytes.Buffer{}); err != nil {
			refused++
		}
	}
	t.Logf("source down: %d of 200 stale-bounded reads served, %d of 200 latest reads refused", ok, refused)
}

// Recovery: a follower cut off in the middle of applying a long backlog, restarted, and brought to the source.
func TestDF230LabRecovery(t *testing.T) {
	src, _ := df230Source(t, 0)
	dst := df230Open(t, t.TempDir())
	src.l.want(200, "PUT", "/v/seed", "x")
	df230Run(t, src, dst, "v", 0)
	for i := range 3000 {
		src.l.want(200, "PUT", fmt.Sprintf("/v/k%04d", i%700), strings.Repeat(fmt.Sprint(i), 100))
	}
	n := 0
	testHook = func(p string) {
		if p == hookFollowGroup {
			if n++; n == 2 {
				panic("cut")
			}
		}
	}
	t0 := time.Now()
	_, err := followRun(context.Background(), followConfig{Source: src.cfg, Dest: dst.cfg, Bucket: "v", Limit: 2500})
	testHook = nil
	cut := time.Since(t0)
	if err == nil {
		t.Fatal("not cut")
	}
	t1 := time.Now()
	dst.reopen()
	reopen := time.Since(t1)
	f, _ := dst.s.FollowShow("v")
	t2 := time.Now()
	rep := df230Run(t, src, dst, "v", 2500)
	again := time.Since(t2)
	df230Same(t, "recovered", src, dst, "v")
	t.Logf("3000 commits behind: cut after %v at generation %d (applying %d); reopen %v; caught up in %v (%d commits, %d resyncs)",
		cut.Round(time.Millisecond), f.Generation, f.Applying, reopen.Round(time.Millisecond), again.Round(time.Millisecond), rep.Commits, rep.Resyncs)
	// The same backlog applied from the start, uncut, for comparison.
	other := df230Open(t, t.TempDir())
	t3 := time.Now()
	df230Run(t, src, other, "v", 2500)
	t.Logf("the whole state, uncut, into a new follower: %v", time.Since(t3).Round(time.Millisecond))
	_ = filepath.Join
}

// Where a follower's plain read spends more than the source's: the same objects in a followed bucket, after following
// stops (same storage, no gate), and written by clients into a bucket of the follower's own.
func TestDF230LabReadCost(t *testing.T) {
	src, _ := df230Source(t, 0)
	dst := df230Open(t, t.TempDir())
	body := strings.Repeat("x", 1024)
	for i := range 200 {
		src.l.want(200, "PUT", fmt.Sprintf("/v/o%03d", i), body)
	}
	df230Run(t, src, dst, "v", 0)
	dst.l.want(200, "PUT", "/own", "")
	for i := range 200 {
		dst.l.want(200, "PUT", fmt.Sprintf("/own/o%03d", i), body)
	}
	measure := func(l *df203Lab, bucket string) time.Duration {
		var d []time.Duration
		for r := range 5 {
			for i := range 200 {
				t0 := time.Now()
				l.want(200, "GET", fmt.Sprintf("/%s/o%03d", bucket, (i+r*37)%200), "")
				d = append(d, time.Since(t0))
			}
		}
		return pct(d, .5)
	}
	for round := range 3 {
		t.Logf("round %d: source %v, followed %v, own bucket at the follower %v", round, measure(src.l, "v"), measure(dst.l, "v"), measure(dst.l, "own"))
	}
	mustOK(t, dst.s.FollowStop("v"))
	for round := range 3 {
		t.Logf("stopped, round %d: source %v, the same bucket %v, own %v", round, measure(src.l, "v"), measure(dst.l, "v"), measure(dst.l, "own"))
	}
}
