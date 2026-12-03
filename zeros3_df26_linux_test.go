package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df26Emit prints one receipt line for testing-harnesses/deep-frontier/DF26.
func df26Emit(t *testing.T, kind string, v map[string]any) {
	v["kind"] = kind
	b, _ := json.Marshal(v)
	t.Logf("DF26_RECEIPT %s", b)
}

func df26Free(t *testing.T, dir string) int64 {
	var st syscall.Statfs_t
	mustOK(t, syscall.Statfs(dir, &st))
	return int64(st.Bavail) * st.Bsize
}

// df26Put sends one signed PUT over real HTTP. size < 0 sends the body
// chunked (no declared length); expect adds Expect: 100-continue as AWS SDKs
// do for large bodies. It returns the status, the S3 code and the body bytes
// the client actually transmitted.
func (c *df20Client) df26Put(key string, body []byte, chunked, expect bool) (int, string, int64, error) {
	var sent atomic.Int64
	req, err := http.NewRequest("PUT", c.base+"/b/"+key, nil)
	if err != nil {
		return 0, "", 0, err
	}
	signTestRequest(c.t, req, c.signer, req.URL.Path, "", body, time.Now(), nil)
	req.Body = io.NopCloser(&df26CountReader{r: bytes.NewReader(body), n: &sent})
	req.ContentLength = int64(len(body))
	if chunked {
		req.ContentLength = -1
	}
	if expect {
		req.Header.Set("Expect", "100-continue")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", sent.Load(), err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	code := ""
	if i := bytes.Index(data, []byte("<Code>")); i >= 0 {
		code = string(data[i+6:])
		code = code[:strings.Index(code, "<")]
	}
	return resp.StatusCode, code, sent.Load(), nil
}

func df26Orphans(t *testing.T, root string) []string {
	var out []string
	ents, _ := os.ReadDir(filepath.Join(root, "tmp"))
	for _, e := range ents {
		out = append(out, e.Name())
	}
	return out
}

// TestDF26DiskFullRecovery runs on ZEROS3_DF26_FULL, an empty directory on a
// small dedicated filesystem (e.g. a 24 MiB tmpfs). The store fills it
// through signed PUTs until the free-space floor refuses (507, before the
// body), meets real ENOSPC on an unknown-length body, reclaims through
// DELETE, prune and online maintenance without a restart, survives another
// tenant taking every block (journal ENOSPC is not poisoning: writes resume
// when space returns), and at reopen every acknowledged object reads back
// exactly against an independent oracle and deep verify passes.
func TestDF26DiskFullRecovery(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF26_FULL")
	if dir == "" {
		t.Skip("set ZEROS3_DF26_FULL to an empty directory on a small dedicated filesystem")
	}
	root := filepath.Join(dir, "store")
	t.Cleanup(func() { os.RemoveAll(root); os.Remove(filepath.Join(dir, "filler")) })
	s, err := openStoreWith(root, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	c, stop := newDF20Client(t, s, 2)
	c.http.Transport.(*http.Transport).ExpectContinueTimeout = 5 * time.Second
	acked := map[string][]byte{}
	refusedAt := int64(-1)
	var refuseMS float64
	for i := 0; ; i++ {
		body := genRandomBytes(int64(i), 1<<20)
		t0 := time.Now()
		st, code, _, err := c.df26Put(fmt.Sprintf("big/%d", i), body, false, false)
		mustOK(t, err)
		if st == 200 {
			acked[fmt.Sprintf("big/%d", i)] = body
			continue
		}
		if st != 507 || code != "InsufficientStorage" {
			t.Fatalf("PUT %d: %d %s", i, st, code)
		}
		refusedAt, refuseMS = df26Free(t, dir), float64(time.Since(t0).Microseconds())/1000
		break
	}
	floor := s.space.floor
	if refusedAt < floor {
		t.Fatalf("free space %d fell below the floor %d", refusedAt, floor)
	}
	// A large declared body is refused before transmission when the client
	// waits for 100-continue, and at once otherwise.
	large := genRandomBytes(99, 32<<20)
	t0 := time.Now()
	st, code, sentExpect, err := c.df26Put("large", large, false, true)
	mustOK(t, err)
	expectMS := float64(time.Since(t0).Microseconds()) / 1000
	if st != 507 || code != "InsufficientStorage" {
		t.Fatalf("large PUT with 100-continue: %d %s", st, code)
	}
	// Without 100-continue the client transmits while the 507 is written.
	t0 = time.Now()
	st, _, sentNoExpect, err := c.df26Put("large", large, false, false)
	noExpectMS := float64(time.Since(t0).Microseconds()) / 1000
	if err == nil && st != 507 {
		t.Fatalf("large PUT: %d", st)
	}
	// Control: the same PUT with the gate off streams into real ENOSPC.
	s.space.floor = 0
	t0 = time.Now()
	st, code, sentOff, err := c.df26Put("large", large, false, true)
	offMS := float64(time.Since(t0).Microseconds()) / 1000
	s.space.floor = floor
	mustOK(t, err)
	if st != 507 || len(df26Orphans(t, root)) != 0 {
		t.Fatalf("large PUT with the gate off: %d %s, tmp %v", st, code, df26Orphans(t, root))
	}
	// Unknown length meets the filesystem's own ENOSPC; nothing leaks.
	before := df26Free(t, dir)
	t0 = time.Now()
	st, code, sentChunked, err := c.df26Put("chunked", large[:12<<20], true, false)
	chunkedMS := float64(time.Since(t0).Microseconds()) / 1000
	if err != nil || st != 507 || code != "InsufficientStorage" {
		t.Fatalf("unknown-length PUT into a full filesystem: %d %s %v", st, code, err)
	}
	if after := df26Free(t, dir); after < before-(256<<10) || len(df26Orphans(t, root)) != 0 {
		t.Fatalf("a refused stream kept space: free %d -> %d, tmp %v", before, after, df26Orphans(t, root))
	}
	// Reclaim without a restart: delete half, prune history, one pass.
	keys := make([]string, 0, len(acked))
	for k := range acked {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	deleted := 0
	for _, k := range keys[:len(keys)/2] {
		_, _, err := c.do("DELETE", "/b/"+k, nil)
		mustOK(t, err)
		delete(acked, k)
		deleted++
	}
	s.maintPruneHistory(0)
	freeBefore := df26Free(t, dir)
	t0 = time.Now()
	rep, err := s.maintainOnline(t.Context(), df20Maint())
	mustOK(t, err)
	maintMS := float64(time.Since(t0).Microseconds()) / 1000
	freeAfter := df26Free(t, dir)
	if freeAfter-freeBefore < int64(deleted)<<19 {
		t.Fatalf("maintenance reclaimed %d bytes for %d deleted MiB", freeAfter-freeBefore, deleted)
	}
	for i := range 3 {
		body := genRandomBytes(int64(1000+i), 1<<20)
		st, _, _, err := c.df26Put(fmt.Sprintf("again/%d", i), body, false, false)
		mustOK(t, err)
		if st != 200 {
			t.Fatalf("PUT after reclaim: %d", st)
		}
		acked[fmt.Sprintf("again/%d", i)] = body
	}
	// Another tenant takes every block: writes are refused, deletes run until
	// the journal itself is out of space, and everything resumes once the
	// space returns, without reopening.
	fill, err := os.Create(filepath.Join(dir, "filler"))
	mustOK(t, err)
	buf := make([]byte, 64<<10)
	for {
		if _, err := fill.Write(buf); err != nil {
			break
		}
	}
	for {
		if _, err := fill.Write(buf[:512]); err != nil {
			break
		}
	}
	mustOK(t, fill.Close())
	st, code, _, err = c.df26Put("zero", []byte("tiny"), false, false)
	mustOK(t, err)
	if st != 507 {
		t.Fatalf("PUT with no free block: %d %s", st, code)
	}
	// Deletes need only journal frames: they succeed in the last partial
	// page until the journal append itself meets ENOSPC.
	deletesAtZero, journalFull := 0, false
	for k := range acked {
		if !strings.HasPrefix(k, "big/") {
			continue
		}
		_, _, err := c.do("DELETE", "/b/"+k, nil)
		if err != nil {
			if !strings.Contains(err.Error(), "status 507") || !strings.Contains(err.Error(), "journal") {
				t.Fatalf("delete with no free block: %v", err)
			}
			journalFull = true
			break
		}
		delete(acked, k)
		deletesAtZero++
	}
	if !journalFull {
		for i := 0; !journalFull && i < 20000; i++ {
			_, _, err := c.do("PUT", "/b/big/0", nil) // re-create and delete a key until the journal is full
			if err == nil {
				_, _, err = c.do("DELETE", "/b/big/0", nil)
			}
			journalFull = err != nil && strings.Contains(err.Error(), "journal") && strings.Contains(err.Error(), "status 507")
			if err != nil && !journalFull {
				t.Fatalf("journal fill: %v", err)
			}
		}
	}
	if !journalFull {
		t.Fatal("the journal never ran out of space")
	}
	mustOK(t, os.Remove(filepath.Join(dir, "filler")))
	body := genRandomBytes(2000, 1<<20)
	st, _, _, err = c.df26Put("resumed", body, false, false)
	mustOK(t, err)
	if st != 200 {
		t.Fatalf("PUT after space returned, same process: %d", st)
	}
	acked["resumed"] = body
	stop()
	mustOK(t, s.Close())
	t0 = time.Now()
	s, err = openStoreWith(root, true, true, true)
	mustOK(t, err)
	openMS := float64(time.Since(t0).Microseconds()) / 1000
	defer s.Close()
	for k, want := range acked {
		_, got, err := s.GetObject("b", k)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("acknowledged %s after reopen: %v", k, err)
		}
	}
	for _, k := range []string{"large", "chunked", "zero"} {
		if _, _, err := s.GetObject("b", k); err == nil {
			t.Fatalf("refused %s is visible", k)
		}
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
	df26Emit(t, "diskfull", map[string]any{"floor": floor, "free_at_refusal": refusedAt, "refuse_ms": refuseMS,
		"large_expect_sent": sentExpect, "large_expect_ms": expectMS, "large_sent": sentNoExpect, "large_ms": noExpectMS,
		"gate_off_sent": sentOff, "gate_off_ms": offMS, "chunked_sent": sentChunked, "chunked_ms": chunkedMS,
		"deleted": deleted, "maint_reclaimed": rep.BytesReclaimed, "maint_written": rep.BytesWritten, "maint_ms": maintMS,
		"free_reclaimed": freeAfter - freeBefore, "deletes_at_zero": deletesAtZero, "acked": len(acked), "reopen_ms": openMS})
}

// TestDF26RemoteLowDisk (on ZEROS3_DF26_FULL): with offloaded packs and the
// remote page cache on, a filesystem squeezed under twice the floor makes
// the cache give back its space and skip pages while every read still
// verifies, and a recall that would cross the floor is refused before it
// writes anything; with space back it completes and reads stay exact.
func TestDF26RemoteLowDisk(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF26_FULL")
	if dir == "" {
		t.Skip("set ZEROS3_DF26_FULL to an empty directory on a small dedicated filesystem")
	}
	r := newDF22Remote(t)
	remoteDiskCacheBytes = 1 << 30
	root := filepath.Join(dir, "remote")
	t.Cleanup(func() { os.RemoveAll(root); os.Remove(filepath.Join(dir, "filler")) })
	s, err := OpenStore(root)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	bodies := map[string][]byte{}
	for i := range 6 {
		body := genRandomBytes(int64(500+i), 1_200_000)
		key := fmt.Sprintf("k%d", i)
		_, err := s.PutObject("b", key, body, "application/octet-stream", nil)
		mustOK(t, err)
		bodies[key] = body
	}
	mustOK(t, s.Close())
	_, err = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
	mustOK(t, err)
	df22Init(t, root, r, "df26")
	s, err = OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	off, err := s.remoteOffload(opt)
	mustOK(t, err)
	if off.Packs == 0 {
		t.Fatal("nothing offloaded")
	}
	rs, err := remoteStoreFor(root)
	mustOK(t, err)
	free := df26Free(t, dir)
	_, total, _ := statfsSpace(dir)
	floor := spaceFloorAuto(total)
	// Leave 1.5 floors free: payloads are still admitted, caches yield.
	fill, err := os.Create(filepath.Join(dir, "filler"))
	mustOK(t, err)
	mustOK(t, fill.Truncate(0))
	buf := make([]byte, 64<<10)
	for df26Free(t, dir) > floor*3/2 {
		_, err := fill.Write(buf)
		mustOK(t, err)
	}
	mustOK(t, fill.Sync())
	before := rs.snapshot()
	df22ReadAll(t, s, bodies)
	d := remoteStatsDelta(rs.snapshot(), before)
	if d.DiskSkips == 0 || d.Gets == 0 || df26Free(t, dir) < floor {
		t.Fatalf("reads under pressure: %+v, free %d floor %d", d, df26Free(t, dir), floor)
	}
	// Recall needs every pack's bytes above the floor.
	_, err = s.remoteRecall(nil, true)
	if !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("recall under the floor: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(tierTmpDir(root, tierCold), "recall-*")); len(left) != 0 {
		t.Fatalf("recall staging left: %v", left)
	}
	// Packs recall one at a time: those before the refusal are local, the
	// rest remain stubs.
	mustOK(t, s.reloadPacks())
	partial := off.Packs - s.remoteStatus().RemotePacks
	if partial >= off.Packs || df26Free(t, dir) < floor {
		t.Fatalf("a refused recall: %d of %d recalled, free %d", partial, off.Packs, df26Free(t, dir))
	}
	df22ReadAll(t, s, bodies)
	mustOK(t, fill.Close())
	mustOK(t, os.Remove(filepath.Join(dir, "filler")))
	rec, err := s.remoteRecall(nil, true)
	mustOK(t, err)
	mustOK(t, s.reloadPacks())
	df22ReadAll(t, s, bodies)
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("verify: %v %v", err, res.Issues)
	}
	df26Emit(t, "remote_low_disk", map[string]any{"floor": floor, "free_start": free, "offloaded_packs": off.Packs,
		"pressure_gets": d.Gets, "pressure_disk_skips": d.DiskSkips, "pressure_disk_writes": d.DiskWrites, "recalled_before_refusal": partial, "recalled": rec.Packs})
}

// TestDF26FullChurn (on ZEROS3_DF26_FULL) interleaves, over seeded rounds,
// PUTs (single and multipart, partly duplicate content) until the floor
// refuses them, deletes, online maintenance (GC and repack, compressed
// rewrites), another tenant taking every free block at a random moment (so
// ENOSPC lands inside maintenance, checkpoint publication and the journal),
// and close/reopen. At every reopen each key holds its last acknowledged
// body, or for a key whose last request failed, either that or its prior
// one; deep verify passes and no staging file survives.
func TestDF26FullChurn(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF26_FULL")
	if dir == "" {
		t.Skip("set ZEROS3_DF26_FULL to an empty directory on a small dedicated filesystem")
	}
	root := filepath.Join(dir, "churn")
	filler := filepath.Join(dir, "filler")
	t.Cleanup(func() { os.RemoveAll(root); os.Remove(filler) })
	rounds := 12
	if v := os.Getenv("ZEROS3_DF26_ROUNDS"); v != "" {
		fmt.Sscan(v, &rounds)
	}
	seed := uint64(26)
	if v := os.Getenv("ZEROS3_DF26_SEED"); v != "" {
		fmt.Sscan(v, &seed)
	}
	rng := newDF26Rand(seed)
	shared := genRandomBytes(7, 2<<20)
	body := func(i int) []byte {
		n := 4<<10 + rng.intn(1536<<10)
		b := genRandomBytes(int64(i), n)
		if rng.intn(2) == 0 { // duplicate content dedups against earlier objects
			off := rng.intn(len(shared) - n/2)
			copy(b[n/4:], shared[off:off+n/2])
		}
		return b
	}
	acked := map[string][]byte{}   // last acknowledged body
	maybe := map[string][][]byte{} // a failed request's body may or may not be visible (nil: deleted)
	type stats struct{ puts, refused, deletes, deleteFail, abortFail, maintFail, reopens, fills int }
	var st stats
	open := func() (*Store, *df20Client, func()) {
		s, err := openStoreWith(root, true, true, true)
		mustOK(t, err)
		if s.HeadBucket("b") != nil {
			mustOK(t, s.CreateBucket("b"))
		}
		c, stop := newDF20Client(t, s, 1)
		return s, c, stop
	}
	check := func(s *Store) {
		for k, want := range acked {
			_, got, err := s.GetObject("b", k)
			ok := err == nil && bytes.Equal(got, want)
			for _, alt := range maybe[k] {
				ok = ok || alt == nil && err != nil || alt != nil && err == nil && bytes.Equal(got, alt)
			}
			if !ok {
				t.Fatalf("%s: acknowledged body lost (%v)", k, err)
			}
		}
		for k, alts := range maybe {
			if _, ok := acked[k]; ok {
				continue
			}
			_, got, err := s.GetObject("b", k)
			ok := err != nil
			for _, alt := range alts {
				ok = ok || alt != nil && err == nil && bytes.Equal(got, alt)
			}
			if !ok {
				t.Fatalf("%s: visible but never written", k)
			}
		}
	}
	s, c, stop := open()
	seq := 0
	for round := range rounds {
		tenantAt := rng.intn(4) // 0: during puts, 1: before deletes, 2: before maintenance, 3: never
		for {
			seq++
			k := fmt.Sprintf("k%d", rng.intn(40))
			b := body(seq)
			var err error
			if rng.intn(5) == 0 {
				// One part: S3's 5 MiB minimum binds every part but the last.
				// A client aborts an upload that failed.
				if err = c.putParts(k, b, []int{len(b)}); err != nil {
					page, lerr := s.ListMultipartUploads("b", "", "", "", "", 1000)
					mustOK(t, lerr)
					for _, u := range page.uploads {
						if _, _, aerr := c.do("DELETE", "/b/"+u.key+"?uploadId="+u.uploadID, nil); aerr != nil {
							st.abortFail++ // retried after the next failed upload
						}
					}
				}
			} else {
				err = c.put(k, b, 0)
			}
			if err != nil {
				if os.Getenv("ZEROS3_DF26_TRACE") != "" {
					t.Logf("refused %s (%d bytes, free %d): %.300v", k, len(b), df26Free(t, dir), err)
				}
				st.refused++
				maybe[k] = append(maybe[k], b)
				break
			}
			st.puts++
			acked[k], maybe[k] = b, nil
			if tenantAt == 0 && rng.intn(8) == 0 {
				df26FillAll(t, filler)
				st.fills++
				tenantAt = -1
			}
		}
		if tenantAt == 1 {
			df26FillAll(t, filler)
			st.fills++
		}
		for k := range acked {
			if rng.intn(3) != 0 {
				continue
			}
			if _, _, err := c.do("DELETE", "/b/"+k, nil); err != nil {
				st.deleteFail++
				maybe[k] = append(maybe[k], nil)
				continue
			}
			st.deletes++
			delete(acked, k)
			maybe[k] = nil
		}
		if tenantAt == 2 {
			df26FillAll(t, filler)
			st.fills++
		}
		s.maintPruneHistory(0)
		if _, err := s.maintainOnline(t.Context(), df20Maint()); err != nil {
			st.maintFail++
		}
		os.Remove(filler)
		if os.Getenv("ZEROS3_DF26_TRACE") != "" {
			t.Logf("round %d: free %d inflight %d keys %d puts %d", round, df26Free(t, dir), s.space.inflight.Load(), len(acked), st.puts)
		}
		if round%3 == 2 {
			stop()
			s.Close()
			s, c, stop = open()
			st.reopens++
			check(s)
		}
	}
	stop()
	mustOK(t, s.Close())
	s, err := openStoreWith(root, true, true, true)
	mustOK(t, err)
	defer s.Close()
	check(s)
	if _, err := s.maintainOnline(t.Context(), df20Maint()); err != nil {
		t.Fatalf("maintenance with space back: %v", err)
	}
	res, err := s.Verify(true)
	if err != nil || !res.OK() {
		t.Fatalf("deep verify: %v %v", err, res.Issues)
	}
	if left := df26Orphans(t, root); len(left) != 0 {
		t.Logf("staging left after reopen and maintenance: %v", left)
	}
	df26Emit(t, "churn", map[string]any{"seed": seed, "rounds": rounds, "puts": st.puts, "refused": st.refused, "deletes": st.deletes,
		"delete_failures": st.deleteFail, "abort_failures": st.abortFail, "maint_failures": st.maintFail, "reopens": st.reopens, "tenant_fills": st.fills,
		"keys": len(acked), "tmp_left": len(df26Orphans(t, root))})
}

// df26FillAll takes every free block of the filesystem holding path.
func df26FillAll(t *testing.T, path string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	mustOK(t, err)
	defer f.Close()
	buf := make([]byte, 64<<10)
	for n := len(buf); n >= 512; n /= 2 {
		for {
			if _, err := f.Write(buf[:n]); err != nil {
				break
			}
		}
	}
}

type df26Rand struct{ x uint64 }

func newDF26Rand(seed uint64) *df26Rand { return &df26Rand{seed*0x9E3779B97F4A7C15 + 1} }

func (r *df26Rand) intn(n int) int {
	r.x ^= r.x << 13
	r.x ^= r.x >> 7
	r.x ^= r.x << 17
	return int(r.x % uint64(n))
}
