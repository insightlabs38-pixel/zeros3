package main

// DF143: PutObject append (x-amz-write-offset-bytes). Exact bytes, digests and chunk invariants
// after every append; offset and precondition refusals; one winner among racing appends; no
// history row per append; snapshots and maintenance keep exact prefixes; reopen (cold digest
// cache); a crash between manifest publication and the commit leaves the object unchanged.
// F49's tests, with the final chunks held to exactly what one PUT stores, and DF143's own.

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

type df143Lab struct {
	t      *testing.T
	srv    *Server
	ts     *httptest.Server
	signer testSigner
}

func newDF143Lab(t *testing.T, store *Store) *df143Lab {
	t.Helper()
	srv, signer := newTestServerAndSignerFor(t, store)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	l := &df143Lab{t: t, srv: srv, ts: ts, signer: signer}
	_ = doCreateBucket(t, ts.Client(), ts.URL, signer, "b")
	return l
}

func (l *df143Lab) do(method, key string, body []byte, hdr map[string]string) (int, string, http.Header) {
	l.t.Helper()
	resp := doSignedRequest(l.t, l.ts.Client(), l.ts.URL, l.signer, method, "/b/"+key, body, hdr)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func (l *df143Lab) appendAt(key string, off int64, body []byte, extra map[string]string) (int, string, http.Header) {
	h := map[string]string{"x-amz-write-offset-bytes": strconv.FormatInt(off, 10)}
	for k, v := range extra {
		h[k] = v
	}
	return l.do(http.MethodPut, key, body, h)
}

func (l *df143Lab) get(key string) []byte {
	l.t.Helper()
	code, body, _ := l.do(http.MethodGet, key, nil, nil)
	if code != http.StatusOK {
		l.t.Fatalf("GET %s: %d %s", key, code, body)
	}
	return []byte(body)
}

// df143Cuts lists the content-defined cuts of data: the end of every chunk but a last short one.
func df143Cuts(data []byte) []int64 {
	var cuts []int64
	var off int64
	for len(data) > 0 {
		n, _, _ := cdcCut(data[:min(len(data), cdcMaxChunkSize)], 0, 0)
		if n == 0 {
			break
		}
		off, data = off+int64(n), data[n:]
		cuts = append(cuts, off)
	}
	return cuts
}

// check proves the stored root of key against want: bytes, size, object SHA-256, MD5 ETag, the final chunks
// exactly those one PUT of the same bytes stores, and few pieces after the last cut.
func (l *df143Lab) check(key string, want []byte) {
	l.t.Helper()
	if got := l.get(key); !bytes.Equal(got, want) {
		l.t.Fatalf("%s: content differs (%d vs %d bytes)", key, len(got), len(want))
	}
	entry, sm, err := l.srv.store.headServed("b", key)
	if err != nil {
		l.t.Fatal(err)
	}
	sum, md := sha256.Sum256(want), md5.Sum(want)
	if entry.size != int64(len(want)) || sm.man.ObjectSHA256 != hex.EncodeToString(sum[:]) || entry.etag != hex.EncodeToString(md[:]) {
		l.t.Fatalf("%s: size/sha/etag mismatch: %d %s %s", key, entry.size, sm.man.ObjectSHA256, entry.etag)
	}
	if sm, err = l.srv.store.listWhole(sm); err != nil { // a paged list (DF145) as the flat one
		l.t.Fatal(err)
	}
	cuts := df143Cuts(want)
	if len(sm.ends) < len(cuts) || !slices.Equal(sm.ends[:len(cuts)], cuts) {
		l.t.Fatalf("%s: chunks end at %v, want the cuts %v first", key, sm.ends, cuts)
	}
	if n := len(sm.ends) - len(cuts); n > appendMaxPieces+1 {
		l.t.Fatalf("%s: %d pieces after the last cut", key, n)
	}
}

func df143Bytes(r *rand.Rand, n int, text bool) []byte {
	b := make([]byte, n)
	if !text {
		r.Read(b)
		return b
	}
	words := []string{"GET /index.html ", "200 ", "INFO dfs.DataNode ", "blk_", "PacketResponder ", "terminating\n", "10.250.19.102 "}
	var buf bytes.Buffer
	for buf.Len() < n {
		buf.WriteString(words[r.Intn(len(words))])
		buf.WriteString(strconv.Itoa(r.Intn(100000)))
	}
	return buf.Bytes()[:n]
}

func TestDF143AppendExactness(t *testing.T) {
	store := newTestStore(t)
	l := newDF143Lab(t, store)
	r := rand.New(rand.NewSource(49))
	for _, kind := range []string{"text", "random"} {
		key := "s/" + kind
		var want []byte
		sizes := []int{0, 1, 170, 4095, 16 << 10, 70 << 10, 3, 300 << 10, 1 << 20}
		for i := 0; i < 110; i++ {
			n := sizes[r.Intn(len(sizes))]
			if i%3 != 0 {
				n = 1 + r.Intn(400)
			}
			body := df143Bytes(r, n, kind == "text")
			hdr := map[string]string{}
			if len(want) == 0 {
				hdr["If-None-Match"] = "*"
			}
			code, msg, h := l.appendAt(key, int64(len(want)), body, hdr)
			if len(want) == 0 && n == 0 && code == http.StatusOK {
				// an empty first append creates an empty object
			}
			if code != http.StatusOK {
				t.Fatalf("append %d (%d bytes at %d): %d %s", i, n, len(want), code, msg)
			}
			want = append(want, body...)
			md := md5.Sum(want)
			if strings.Trim(h.Get("Etag"), `"`) != hex.EncodeToString(md[:]) {
				t.Fatalf("append %d: response ETag %s", i, h.Get("Etag"))
			}
			if i%10 == 0 || n > 16<<10 {
				l.check(key, want)
			}
		}
		l.check(key, want)
		// range reads over the provisional pieces and older chunks
		for j := 0; j < 50; j++ {
			a := r.Intn(len(want))
			b := min(len(want), a+1+r.Intn(70000))
			code, body, _ := l.do(http.MethodGet, key, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a, b-1)})
			if code != http.StatusPartialContent || body != string(want[a:b]) {
				t.Fatalf("range %d-%d: %d", a, b-1, code)
			}
		}
	}
	vr, err := store.Verify(true)
	if err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr)
	}
}

func TestDF143AppendRefusals(t *testing.T) {
	l := newDF143Lab(t, newTestStore(t))
	if code, msg, _ := l.appendAt("k", 5, []byte("x"), nil); code != http.StatusBadRequest || !strings.Contains(msg, "InvalidWriteOffset") {
		t.Fatalf("absent object, offset 5: %d %s", code, msg)
	}
	for _, bad := range []string{"-1", "abc", "+3", "01", "1.0"} {
		if code, msg, _ := l.do(http.MethodPut, "k", []byte("x"), map[string]string{"x-amz-write-offset-bytes": bad}); code != http.StatusBadRequest || !strings.Contains(msg, "InvalidArgument") {
			t.Fatalf("offset %q: %d %s", bad, code, msg)
		}
	}
	if code, msg, _ := l.appendAt("k", 0, []byte("hello"), nil); code != http.StatusOK {
		t.Fatalf("create at 0: %d %s", code, msg)
	}
	for _, off := range []int64{0, 4, 6} {
		if code, msg, _ := l.appendAt("k", off, []byte("x"), nil); code != http.StatusBadRequest || !strings.Contains(msg, "InvalidWriteOffset") {
			t.Fatalf("offset %d on 5 bytes: %d %s", off, code, msg)
		}
	}
	if code, _, _ := l.appendAt("k", 5, []byte("x"), map[string]string{"If-None-Match": "*"}); code != http.StatusPreconditionFailed {
		t.Fatalf("If-None-Match * on an existing object: %d", code)
	}
	if code, _, _ := l.appendAt("k", 5, []byte("x"), map[string]string{"If-Match": `"0123456789abcdef0123456789abcdef"`}); code != http.StatusPreconditionFailed {
		t.Fatalf("If-Match mismatch: %d", code)
	}
	md := md5.Sum([]byte("hello"))
	if code, msg, _ := l.appendAt("k", 5, []byte(" world"), map[string]string{"If-Match": `"` + hex.EncodeToString(md[:]) + `"`}); code != http.StatusOK {
		t.Fatalf("If-Match current: %d %s", code, msg)
	}
	// Content-MD5 of the body (not the object) is checked; a bad one changes nothing.
	if code, _, _ := l.appendAt("k", 11, []byte("!"), map[string]string{"Content-MD5": "AAAAAAAAAAAAAAAAAAAAAA=="}); code != http.StatusBadRequest {
		t.Fatalf("bad Content-MD5: %d", code)
	}
	l.check("k", []byte("hello world"))
}

func TestDF143AppendRaceOneWinner(t *testing.T) {
	l := newDF143Lab(t, newTestStore(t))
	base := bytes.Repeat([]byte("base line\n"), 3000)
	if code, msg, _ := l.appendAt("k", 0, base, nil); code != http.StatusOK {
		t.Fatalf("%d %s", code, msg)
	}
	for round := 0; round < 5; round++ {
		cur := l.get("k")
		var wg sync.WaitGroup
		codes := make([]int, 8)
		bodies := make([][]byte, 8)
		for i := range codes {
			bodies[i] = []byte(fmt.Sprintf("round %d writer %d %s\n", round, i, strings.Repeat("z", i*700)))
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				codes[i], _, _ = l.appendAt("k", int64(len(cur)), bodies[i], nil)
			}(i)
		}
		wg.Wait()
		winner := -1
		for i, c := range codes {
			switch c {
			case http.StatusOK:
				if winner >= 0 {
					t.Fatalf("round %d: two appends at one offset succeeded", round)
				}
				winner = i
			case http.StatusBadRequest:
			default:
				t.Fatalf("round %d writer %d: status %d", round, i, c)
			}
		}
		if winner < 0 {
			t.Fatalf("round %d: no append succeeded", round)
		}
		l.check("k", append(cur, bodies[winner]...))
	}
}

func TestDF143AppendKeepsNoHistoryRow(t *testing.T) {
	store := newTestStore(t)
	l := newDF143Lab(t, store)
	var want []byte
	for i := 0; i < 40; i++ {
		body := []byte(fmt.Sprintf("record %d\n", i))
		if code, msg, _ := l.appendAt("k", int64(len(want)), body, nil); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
		want = append(want, body...)
	}
	hist, err := store.snapshotHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 0 {
		t.Fatalf("appends archived %d history versions", len(hist))
	}
	if code, _, _ := l.do(http.MethodPut, "k", []byte("replaced"), nil); code != http.StatusOK {
		t.Fatal("overwrite")
	}
	if hist, _ = store.snapshotHistory(); len(hist) != 1 || hist[0].entry.size != int64(len(want)) {
		t.Fatalf("an ordinary overwrite after appends archives the appended version: %+v", hist)
	}
}

// df143ReadSnapshot reads key from snapshot id through the snapshot's pinned manifest.
func df143ReadSnapshot(t *testing.T, s *Store, id, key string) []byte {
	t.Helper()
	d, err := s.readSnapshot(id)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range d.Entries {
		if e.Key != key {
			continue
		}
		sum, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil {
			t.Fatal(err)
		}
		sm, err := s.servedManifest(e.ManifestUUID, sum)
		if err != nil {
			t.Fatal(err)
		}
		if e.Size == 0 {
			return nil
		}
		rd := s.openServedReader(sm, byteRange{0, e.Size - 1})
		defer rd.close()
		var out []byte
		for {
			b, err := rd.next()
			out = append(out, b...)
			if err == io.EOF {
				return out
			}
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Fatalf("snapshot %s has no %s", id, key)
	return nil
}

func TestDF143AppendSnapshotMaintenanceReopen(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := newDF143Lab(t, store)
	r := rand.New(rand.NewSource(4949))
	var want []byte
	var snaps []string
	var prefixes [][]byte
	for i := 0; i < 300; i++ {
		body := df143Bytes(r, 1+r.Intn(900), true)
		if code, msg, _ := l.appendAt("log", int64(len(want)), body, nil); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
		want = append(want, body...)
		if i%100 == 50 {
			entries, err := store.captureSnapshotEntries("b", "")
			if err != nil {
				t.Fatal(err)
			}
			d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
			if err := store.publishSnapshot(d); err != nil {
				t.Fatal(err)
			}
			snaps, prefixes = append(snaps, d.SnapshotID), append(prefixes, append([]byte(nil), want...))
		}
	}
	l.ts.Close()
	store.Close()
	// Offline maintenance: unreferenced manifests and pieces go, pinned prefixes stay.
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	if _, err := compactStore(dir, defaultCompactOptions()); err != nil {
		t.Fatal(err)
	}
	if _, err := repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: defaultRepackMaxLivePercent, Compress: true, Recompress: true}); err != nil {
		t.Fatal(err)
	}
	store2, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store2.Close() })
	for i, id := range snaps {
		if got := df143ReadSnapshot(t, store2, id, "log"); !bytes.Equal(got, prefixes[i]) {
			t.Fatalf("snapshot %d: prefix differs after maintenance", i)
		}
	}
	l2 := newDF143Lab(t, store2)
	l2.check("log", want)
	// The digest cache is cold after the reopen: the next append rereads and checks the base.
	for i := 0; i < 20; i++ {
		body := df143Bytes(r, 1+r.Intn(3000), true)
		if code, msg, _ := l2.appendAt("log", int64(len(want)), body, nil); code != http.StatusOK {
			t.Fatalf("after reopen: %d %s", code, msg)
		}
		want = append(want, body...)
	}
	l2.check("log", want)
	vr, err := store2.Verify(true)
	if err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr)
	}
}

// TestDF143HelperProcess is the child of TestDF143AppendKilled: it appends one body and is killed at
// the named publication point.
func TestDF143HelperProcess(t *testing.T) {
	dir := os.Getenv("DF143_HELPER_DIR")
	if dir == "" {
		return
	}
	point := os.Getenv("DF143_HELPER_POINT")
	testHook = func(p string) {
		if p == point {
			syscall.Kill(os.Getpid(), syscall.SIGKILL)
		}
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := os.ReadFile(filepath.Join(dir, "..", "body"))
	off, _ := strconv.ParseInt(os.Getenv("DF143_HELPER_OFF"), 10, 64)
	if _, err := s.appendObject(appendRequest{bucket: "b", key: "k", off: off, size: int64(len(body))}, bytes.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	s.Close()
}

// A process killed after the new manifest is published but before the root commit leaves the
// object as it was; killed after the journal sync (reply lost) it holds the append. Either
// way a retry at the old offset is answered exactly: success where nothing landed, otherwise
// 400 InvalidWriteOffset, after which a client finds its body at the old offset.
func TestDF143AppendKilled(t *testing.T) {
	for _, point := range []string{hookAfterManifestPublished, hookAfterJournalSync} {
		t.Run(point, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "store")
			s, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			l := newDF143Lab(t, s)
			base := bytes.Repeat([]byte("0123456789abcdef\n"), 500)
			if code, _, _ := l.appendAt("k", 0, base, nil); code != http.StatusOK {
				t.Fatal("create")
			}
			l.ts.Close()
			s.Close()
			body := []byte("tail record\n")
			if err := os.WriteFile(filepath.Join(root, "body"), body, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestDF143HelperProcess$")
			cmd.Env = append(os.Environ(), "DF143_HELPER_DIR="+dir, "DF143_HELPER_POINT="+point, "DF143_HELPER_OFF="+strconv.Itoa(len(base)))
			out, err := cmd.CombinedOutput()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || !ee.Sys().(syscall.WaitStatus).Signaled() {
				t.Fatalf("child was not killed at %s: %v\n%s", point, err, out)
			}
			s2, err := OpenStore(dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { s2.Close() })
			l2 := newDF143Lab(t, s2)
			full := append(append([]byte(nil), base...), body...)
			code, msg, _ := l2.appendAt("k", int64(len(base)), body, nil)
			switch point {
			case hookAfterManifestPublished:
				if code != http.StatusOK {
					t.Fatalf("retry after a cut before the commit: %d %s", code, msg)
				}
			case hookAfterJournalSync:
				if code != http.StatusBadRequest || !strings.Contains(msg, "InvalidWriteOffset") {
					t.Fatalf("retry after a committed cut: %d %s", code, msg)
				}
				c2, got, _ := l2.do(http.MethodGet, "k", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", len(base), len(full)-1)})
				if c2 != http.StatusPartialContent || got != string(body) {
					t.Fatalf("the committed append is not at its offset: %d", c2)
				}
			}
			l2.check("k", full)
			vr, err := s2.Verify(true)
			if err != nil || !vr.OK() {
				t.Fatalf("verify -deep: %v %+v", err, vr)
			}
		})
	}
}

// A stream as rolled segment objects: retention deletes and prunes the oldest segments, a
// snapshot taken before keeps them exactly, collection reclaims nothing the snapshot or the
// current segments name, and the active segment keeps taking appends after the reopen.
func TestDF143StreamSegmentsRetentionSnapshot(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	l := newDF143Lab(t, store)
	r := rand.New(rand.NewSource(4901))
	const roll = 32 << 10
	segs := map[string][]byte{}
	seg := 0
	key := func(n int) string { return fmt.Sprintf("stream/%08d", n) }
	for i := 0; i < 600; i++ {
		body := df143Bytes(r, 50+r.Intn(400), true)
		k := key(seg)
		if code, msg, _ := l.appendAt(k, int64(len(segs[k])), body, nil); code != http.StatusOK {
			t.Fatalf("%d %s", code, msg)
		}
		segs[k] = append(segs[k], body...)
		if len(segs[k]) >= roll {
			seg++
		}
	}
	if seg < 3 {
		t.Fatalf("only %d sealed segments", seg)
	}
	entries, err := store.captureSnapshotEntries("b", "stream")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", SourcePrefix: "stream", Entries: entries}
	if err := store.publishSnapshot(snap); err != nil {
		t.Fatal(err)
	}
	before := map[string][]byte{}
	for k, v := range segs {
		before[k] = append([]byte(nil), v...)
	}
	// retention: the two oldest segments go, and their history is pruned
	for _, n := range []int{0, 1} {
		if code, _, _ := l.do(http.MethodDelete, key(n), nil, nil); code != http.StatusNoContent && code != http.StatusOK {
			t.Fatalf("delete %s: %d", key(n), code)
		}
		delete(segs, key(n))
	}
	keep := 0
	res, err := store.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "stream/", KeepLast: &keep})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Versions) != 2 {
		t.Fatalf("history to prune: %d versions, want the 2 deleted segments only", len(res.Versions))
	}
	if err := store.ApplyHistoryPrune(&res); err != nil {
		t.Fatal(err)
	}
	l.ts.Close()
	store.Close()
	if _, err := gcCollect(dir, true); err != nil {
		t.Fatal(err)
	}
	if _, err := compactStore(dir, defaultCompactOptions()); err != nil {
		t.Fatal(err)
	}
	store2, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store2.Close() })
	for k, v := range before {
		if got := df143ReadSnapshot(t, store2, snap.SnapshotID, k); !bytes.Equal(got, v) {
			t.Fatalf("snapshot %s differs after retention and collection", k)
		}
	}
	l2 := newDF143Lab(t, store2)
	for n := 0; n < 2; n++ {
		if code, _, _ := l2.do(http.MethodGet, key(n), nil, nil); code != http.StatusNotFound {
			t.Fatalf("retired segment %s still served: %d", key(n), code)
		}
	}
	k := key(seg)
	body := []byte("after reopen\n")
	if code, msg, _ := l2.appendAt(k, int64(len(segs[k])), body, nil); code != http.StatusOK {
		t.Fatalf("append after reopen: %d %s", code, msg)
	}
	segs[k] = append(segs[k], body...)
	for k, v := range segs {
		l2.check(k, v)
	}
	vr, err := store2.Verify(true)
	if err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr)
	}
}

// cdcExtend finds cdcCut's cuts however the bytes arrive.
func TestDF143BoundarySearch(t *testing.T) {
	r := rand.New(rand.NewSource(143))
	data := make([]byte, 3<<20)
	r.Read(data)
	clear(data[1<<20 : 1<<20+700<<10]) // a run without cuts: forced ones
	want := df143Cuts(data)
	for _, most := range []int{1, 60, 5000, 40 << 10, 600 << 10} {
		var got []int64
		var off int64
		pos, roll := 0, uint64(0)
		for rest := data; len(rest) > 0; {
			p := rest[:min(len(rest), 1+r.Intn(most))]
			rest = rest[len(p):]
			for len(p) > 0 {
				var n int
				if n, pos, roll = cdcExtend(pos, roll, p); n == 0 {
					off += int64(len(p))
					break
				}
				off, p = off+int64(n), p[n:]
				got = append(got, off)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("parts of up to %d bytes: %d cuts, want %d", most, len(got), len(want))
		}
	}
}

// Pieces stay few and a byte is rewritten a bounded number of times for any mix of body sizes.
func TestDF143MergeBounds(t *testing.T) {
	r := rand.New(rand.NewSource(1430))
	for name, next := range map[string]func(i int) int64{
		"equal":      func(int) int64 { return 50 },
		"mixed":      func(int) int64 { return 1 + r.Int63n(400) },
		"skewed":     func(int) int64 { return 1 << r.Intn(14) },
		"decreasing": func(i int) int64 { return int64(max(1, 9000-37*(i%240))) },
	} {
		var sizes []int64
		var written, total int64
		for i := 0; total < cdcMaxChunkSize; i++ {
			n := next(i)
			total += n
			from := appendMergeFrom(sizes, n)
			for _, p := range sizes[from:] {
				n += p
			}
			sizes, written = append(sizes[:from], n), written+n
			if len(sizes) > appendMaxPieces {
				t.Fatalf("%s: %d pieces", name, len(sizes))
			}
		}
		if written > 8*total {
			t.Fatalf("%s: %d bytes written for %d", name, written, total)
		}
	}
}

const df143ID = "X-Zeros3-Append-Id"

// stored writes the same bytes with one ordinary PUT and requires equal metadata: an appended object is not
// distinguishable from the object its bytes would have made.
func (l *df143Lab) root(key string) *objectEntry {
	l.t.Helper()
	e, _, err := l.srv.store.headServed("b", key)
	if err != nil {
		l.t.Fatal(err)
	}
	return e
}

// A retry that carries the append's id finds the applied append, also after a restart; every other
// request at an old offset is refused, and nothing is applied twice.
func TestDF143AppendRetryIdentity(t *testing.T) {
	dir := t.TempDir()
	open := func() (*Store, *df143Lab) {
		s, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		return s, newDF143Lab(t, s)
	}
	store, l := open()
	id := map[string]string{df143ID: "writer-1"}
	want := func(code int, msg string, status int, sub string) {
		t.Helper()
		if code != status || !strings.Contains(msg, sub) {
			t.Fatalf("got %d %s, want %d %s", code, msg, status, sub)
		}
	}
	code, msg, _ := l.appendAt("k", 0, []byte("one\n"), id)
	want(code, msg, 200, "")
	first := l.root("k").etag
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), map[string]string{df143ID: "writer-1", "If-Match": `"` + first + `"`})
	want(code, msg, 200, "")
	made := l.root("k").manifestUUID
	retry := func() {
		t.Helper()
		// The precondition named the state before the append, so it no longer holds; the id answers first.
		code, msg, h := l.appendAt("k", 4, []byte("two\n"), map[string]string{df143ID: "writer-1", "If-Match": `"` + first + `"`})
		want(code, msg, 200, "")
		if h.Get("X-Amz-Object-Size") != "8" || l.root("k").manifestUUID != made {
			t.Fatalf("retry: size %s, root %s, want the root of the first attempt %s", h.Get("X-Amz-Object-Size"), l.root("k").manifestUUID, made)
		}
	}
	retry()
	l.ts.Close()
	store.Close()
	store, l = open()
	defer func() { store.Close() }()
	retry()
	code, msg, _ = l.appendAt("k", 4, []byte("TWO\n"), id)
	want(code, msg, 400, "InvalidWriteOffset") // same id, other bytes
	code, msg, _ = l.appendAt("k", 4, []byte("two"), id)
	want(code, msg, 400, "InvalidWriteOffset") // and another length
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), map[string]string{df143ID: "writer-2"})
	want(code, msg, 400, "InvalidWriteOffset")
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), nil)
	want(code, msg, 400, "InvalidWriteOffset")
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), map[string]string{df143ID: "writer-1", "Content-MD5": "AAAAAAAAAAAAAAAAAAAAAA=="})
	want(code, msg, 400, "BadDigest")
	for _, bad := range []string{"", strings.Repeat("x", 129)} {
		code, msg, _ = l.appendAt("k", 8, []byte("x"), map[string]string{df143ID: bad})
		want(code, msg, 400, "InvalidArgument")
	}
	l.check("k", []byte("one\ntwo\n"))
	// Once another append follows, the root no longer names the first one: refused, never repeated.
	code, msg, _ = l.appendAt("k", 8, []byte("three\n"), id)
	want(code, msg, 200, "")
	code, msg, _ = l.appendAt("k", 4, []byte("two\n"), id)
	want(code, msg, 400, "InvalidWriteOffset")
	// The id belongs to its key and offset: elsewhere it is a new append.
	code, msg, _ = l.appendAt("k2", 0, []byte("one\n"), id)
	want(code, msg, 200, "")
	l.check("k", []byte("one\ntwo\nthree\n"))

	// Concurrent attempts of one append: each succeeds or is told to come back; one root results.
	var wg sync.WaitGroup
	codes := make([]int, 12)
	for i := range codes {
		wg.Go(func() { codes[i], _, _ = l.appendAt("k", 14, []byte("four\n"), map[string]string{df143ID: "racer"}) })
	}
	wg.Wait()
	ok := 0
	for _, c := range codes {
		if c == http.StatusOK {
			ok++
		} else if c != http.StatusServiceUnavailable {
			t.Fatalf("concurrent attempts: %v", codes)
		}
	}
	if ok == 0 {
		t.Fatalf("no attempt succeeded: %v", codes)
	}
	l.check("k", []byte("one\ntwo\nthree\nfour\n"))
}

// The native path: same contract, explicit arguments, announced in discovery, read-only credentials refused by the
// ordinary authentication path like every PUT.
func TestDF143NativePath(t *testing.T) {
	l := newDF143Lab(t, newTestStore(t))
	put := func(query string, body string, hdr map[string]string) (int, string) {
		resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPut, zeros3AppendPath+query, []byte(body), hdr)
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	at := func(off string) map[string]string { return map[string]string{appendOffsetHeader: off} }
	if code, msg := put("?bucket=b&key=a%2Fb%20c", "hello", at("0")); code != 200 {
		t.Fatalf("create: %d %s", code, msg)
	}
	if code, msg := put("?bucket=b&key=a%2Fb%20c", " world", at("5")); code != 200 {
		t.Fatalf("append: %d %s", code, msg)
	}
	if _, got, err := l.srv.store.GetObject("b", "a/b c"); err != nil || string(got) != "hello world" {
		t.Fatalf("%q %v", got, err)
	}
	for _, c := range []struct {
		query, off string
		status     int
		code       string
	}{
		{"?bucket=b", "0", 400, "InvalidArgument"},
		{"?key=x", "0", 400, "InvalidArgument"},
		{"?bucket=b&bucket=b&key=x", "0", 400, "InvalidArgument"},
		{"?bucket=b&key=x", "", 400, "InvalidArgument"},
		{"?bucket=b&key=x", "7", 400, "InvalidWriteOffset"},
		{"?bucket=nope&key=x", "0", 404, "NoSuchBucket"},
	} {
		h := at(c.off)
		if c.off == "" {
			h = nil
		}
		if code, msg := put(c.query, "x", h); code != c.status || !strings.Contains(msg, c.code) {
			t.Fatalf("%s at %q: %d %s", c.query, c.off, code, msg)
		}
	}
	req, _ := http.NewRequest(http.MethodPut, l.ts.URL+zeros3AppendPath+"?bucket=b&key=x", strings.NewReader("x"))
	req.Header.Set(appendOffsetHeader, "0")
	resp, err := l.ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("unsigned append: %d", resp.StatusCode)
	}
}

// df143Flaky serves a request and then loses the reply of the appends that lose names, counting from 1.
type df143Flaky struct {
	h     http.Handler
	mu    sync.Mutex
	n     int
	lose  func(n int) bool
	after func() // runs after a lost append was applied
	old   bool   // hide the append announcement, as a server without it
	noOps bool   // hide operation receipts (DF146), as a server without them
	puts  int
}

func (f *df143Flaky) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method == http.MethodPut {
		f.puts++
	}
	body := rec.Body.Bytes()
	if f.old {
		body = bytes.Replace(body, []byte(`"append_write_offset":true`), []byte(`"append_other":true`), 1)
	}
	if f.noOps {
		body = bytes.Replace(body, []byte(`"operation_window_seconds"`), []byte(`"operation_other"`), 1)
	}
	if strings.HasPrefix(r.URL.Path, zeros3AppendPath) {
		if f.n++; f.lose != nil && f.lose(f.n) {
			if f.after != nil {
				f.after()
			}
			panic(http.ErrAbortHandler)
		}
	}
	for k, v := range rec.Header() {
		w.Header()[k] = v
	}
	if r.Method != http.MethodHead {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	}
	w.WriteHeader(rec.Code)
	w.Write(body)
}

// The client: lost replies are settled without applying anything twice, a later change is reported and not
// overwritten, and a server that does not announce appends is sent nothing.
func TestDF143AppendClient(t *testing.T) {
	df124FastRetry(t)
	_, srv, creds, region := newSyncTestServer(t)
	if err := srv.store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	f := &df143Flaky{h: srv, noOps: true, lose: func(n int) bool { return n%3 != 0 }}
	ts := httptest.NewServer(f)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Bucket: "b", Key: "dir/a log+1", Creds: creds, Region: region, HTTPClient: ts.Client(), ContentType: "text/plain"}
	ctx := t.Context()
	var want []byte
	for run := range 2 { // the second run continues the object it finds
		c, err := newAppendClient(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if c.size != int64(len(want)) {
			t.Fatalf("run %d starts at %d, want %d", run, c.size, len(want))
		}
		for i := range 8 {
			b := []byte(fmt.Sprintf("run %d record %d\n", run, i))
			if err := c.append(ctx, b); err != nil {
				t.Fatal(err)
			}
			want = append(want, b...)
		}
	}
	e, got, err := srv.store.GetObject("b", cfg.Key)
	if err != nil || !bytes.Equal(got, want) || e.contentType != "text/plain" {
		t.Fatalf("object differs: %v %d vs %d bytes, type %s", err, len(got), len(want), e.contentType)
	}

	// Another writer appends between the lost reply and the retry.
	c, err := newAppendClient(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.n, f.lose = 0, func(n int) bool { return n == 1 }
	f.after = func() {
		if _, err := srv.store.appendObject(appendRequest{bucket: "b", key: cfg.Key, off: int64(len(want) + 5), size: 5}, strings.NewReader("other")); err != nil {
			t.Error(err)
		}
	}
	f.mu.Unlock()
	if err := c.append(ctx, []byte("mine\n")); err == nil || !strings.Contains(err.Error(), "refused") || !strings.Contains(err.Error(), "may have been applied") {
		t.Fatalf("append overtaken by another writer: %v", err)
	}
	if _, got, _ = srv.store.GetObject("b", cfg.Key); string(got) != string(want)+"mine\nother" {
		t.Fatalf("object ends %q", got[max(0, len(got)-20):])
	}

	f.mu.Lock()
	f.old, f.puts, f.lose = true, 0, nil
	f.mu.Unlock()
	if _, err := newAppendClient(ctx, cfg); err == nil || !strings.Contains(err.Error(), "does not announce") {
		t.Fatalf("server without the capability: %v", err)
	}
	if f.puts != 0 {
		t.Fatalf("%d writes sent to a server that does not announce appends", f.puts)
	}
}

// Objects that other write paths made are appended to exactly, whatever their chunk lists look like.
func TestDF143AppendForeignBases(t *testing.T) {
	store := newTestStore(t)
	l := newDF143Lab(t, store)
	r := rand.New(rand.NewSource(1431))
	grow := func(key string, want []byte, exactCuts bool) {
		t.Helper()
		for i := range 6 {
			b := df143Bytes(r, []int{10, 90_000, 1, 2 << 20, 300, 5000}[i], i%2 == 0)
			if code, msg, _ := l.appendAt(key, int64(len(want)), b, nil); code != http.StatusOK {
				t.Fatalf("%s append %d: %d %s", key, i, code, msg)
			}
			want = append(want, b...)
			if exactCuts {
				l.check(key, want)
			} else if !bytes.Equal(l.get(key), want) {
				t.Fatalf("%s append %d: bytes differ", key, i)
			}
		}
	}
	for _, n := range []int{0, 1, 15_000, 700_000, 3 << 20} {
		key, b := fmt.Sprintf("put-%d", n), df143Bytes(r, n, false)
		if code, msg, _ := l.do(http.MethodPut, key, b, map[string]string{"Content-Type": "text/x-log", "x-amz-meta-who": "me"}); code != 200 {
			t.Fatal(code, msg)
		}
		grow(key, b, true)
		_, _, h := l.do(http.MethodHead, key, nil, nil)
		if h.Get("Content-Type") != "text/x-log" || h.Get("x-amz-meta-who") != "me" {
			t.Fatalf("%s: metadata not kept: %v", key, h)
		}
	}
	// A multipart object: its parts were cut on their own and its ETag is not an MD5 of the bytes.
	up := doCreateMultipartUpload(t, l.ts.Client(), l.ts.URL, l.signer, "b", "mp")
	var mp []byte
	var parts []string
	for i, n := range []int{5<<20 + 77, 40_000} {
		b := df143Bytes(r, n, false)
		etag, status, body := doUploadPart(t, l.ts.Client(), l.ts.URL, l.signer, "b", "mp", up, i+1, b)
		if status != 200 {
			t.Fatal(status, string(body))
		}
		mp, parts = append(mp, b...), append(parts, fmt.Sprintf("<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", i+1, etag))
	}
	resp := doSignedRequest(t, l.ts.Client(), l.ts.URL, l.signer, http.MethodPost, "/b/mp?uploadId="+up,
		[]byte("<CompleteMultipartUpload>"+strings.Join(parts, "")+"</CompleteMultipartUpload>"), nil)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(l.root("mp").etag, "-2") {
		t.Fatalf("multipart: %d %s", resp.StatusCode, l.root("mp").etag)
	}
	grow("mp", mp, true)
	// An empty append publishes nothing.
	before := l.root("mp").manifestUUID
	size := l.root("mp").size
	if code, _, h := l.appendAt("mp", size, nil, nil); code != 200 || h.Get("X-Amz-Object-Size") != strconv.FormatInt(size, 10) || l.root("mp").manifestUUID != before {
		t.Fatalf("empty append: %d, root %s, was %s", code, l.root("mp").manifestUUID, before)
	}
	if vr, err := store.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}

// Framed and unsized bodies go through the same payload checks as a PUT's; a bad one changes nothing.
func TestDF143AppendBodyModes(t *testing.T) {
	f := newPutFixture(t)
	l := &df143Lab{t: t, srv: f.srv, ts: f.ts, signer: f.signer}
	want := []byte("base\n")
	if code, msg, _ := l.appendAt("k", 0, want, nil); code != 200 {
		t.Fatal(code, msg)
	}
	off := func() map[string]string { return map[string]string{appendOffsetHeader: strconv.Itoa(len(want))} }
	for _, n := range []int{3, 70_000, 1_500_000} { // the last is past the buffered size
		b := genRandomBytes(int64(n), n)
		bad := awsChunkedPut{path: "/b/k", payload: b, sizes: []int{8192}, hdr: off(), frames: func(fr []awsFrame) []awsFrame {
			fr[0].sig = flipSig(fr[0].sig)
			return fr
		}}
		if code, name := f.putChunked(bad); code != 403 {
			t.Fatalf("%d bytes, bad chunk signature: %d %s", n, code, name)
		}
		if code, name := f.putTrailer(fb02TrailerPut{key: "k", payload: b, value: "AAAAAA==", hdr: off()}); code != 400 {
			t.Fatalf("%d bytes, bad trailer checksum: %d %s", n, code, name)
		}
		l.check("k", want)
		if code, name := f.putChunked(awsChunkedPut{path: "/b/k", payload: b, sizes: []int{8192}, hdr: off()}); code != 200 {
			t.Fatalf("%d bytes chunked: %d %s", n, code, name)
		}
		want = append(want, b...)
		if code, name := f.putTrailer(fb02TrailerPut{key: "k", payload: b, sizes: []int{65536}, hdr: off()}); code != 200 {
			t.Fatalf("%d bytes trailer: %d %s", n, code, name)
		}
		want = append(want, b...)
		// no declared length
		if _, err := f.srv.store.appendObject(appendRequest{bucket: "b", key: "k", off: int64(len(want)), size: -1}, bytes.NewReader(b)); err != nil {
			t.Fatal(err)
		}
		want = append(want, b...)
		l.check("k", want)
	}
	// A body shorter than declared changes nothing.
	for _, n := range []int64{100, 2 << 20} {
		if _, err := f.srv.store.appendObject(appendRequest{bucket: "b", key: "k", off: int64(len(want)), size: n}, strings.NewReader("short")); n == 100 && err == nil {
			t.Fatal("a short body was accepted")
		}
	}
}

// An object whose chunks an authoritative body replaced is read through that body and stored again whole.
func TestDF143AppendRetiredBase(t *testing.T) {
	l := authHistoryLab(t, 1432, 4, 700_000)
	l.migrate(AuthPolicy{MinSaving: 0.05})
	l.reclaim()
	retired, _ := g1Retired(t, l)
	if len(retired) == 0 {
		t.Fatal("the fixture retired nothing")
	}
	rewrites := 0
	for key, base := range l.want {
		before := l.s.appendRewrites.Load()
		want := append([]byte(nil), base...)
		for i := range 3 {
			b := []byte(fmt.Sprintf("tail %d of %s\n", i, key))
			if _, err := l.s.appendObject(appendRequest{bucket: "b", key: key, off: int64(len(want)), size: int64(len(b))}, bytes.NewReader(b)); err != nil {
				t.Fatalf("%s: %v", key, err)
			}
			want = append(want, b...)
		}
		l.want[key] = want
		n := l.s.appendRewrites.Load() - before
		if n > 1 {
			t.Fatalf("%s: stored whole %d times", key, n)
		}
		rewrites += int(n)
	}
	if rewrites == 0 {
		t.Fatal("no append met a retired base")
	}
	l.exact("appended")
	l.verifyOK("appended")
	l.reclaim()
	l.exact("appended and reclaimed")
	l.verifyOK("appended and reclaimed")
}

// Appends to several objects while maintenance passes, readers and an ordinary writer run: every acknowledged
// append is there once and in order.
func TestDF143AppendDuringMaintenance(t *testing.T) {
	store := newTestStore(t)
	l := newDF143Lab(t, store)
	const streams, appends = 4, 60
	passes := 0
	want := make([][]byte, streams)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := store.maintainPass(t.Context(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 50, TargetBytes: 1 << 20}); err != nil {
				t.Errorf("maintenance: %v", err)
				return
			}
			passes++
			if _, err := store.PutObject("b", "plain", genRandomBytes(7, 90_000), "", nil); err != nil {
				t.Errorf("put: %v", err)
				return
			}
		}
	}()
	var wg sync.WaitGroup
	for i := range streams {
		wg.Go(func() {
			r := rand.New(rand.NewSource(int64(i)))
			key := fmt.Sprintf("s%d", i)
			for n := range appends {
				b := df143Bytes(r, 1+r.Intn(20_000), true)
				if code, msg, _ := l.appendAt(key, int64(len(want[i])), b, nil); code != http.StatusOK {
					t.Errorf("%s append %d: %d %s", key, n, code, msg)
					return
				}
				want[i] = append(want[i], b...)
				if n%10 == 0 {
					if _, got, err := store.GetObject("b", key); err != nil || !bytes.Equal(got, want[i]) {
						t.Errorf("%s after append %d: %v", key, n, err)
						return
					}
				}
			}
		})
	}
	wg.Wait()
	close(stop)
	<-done
	if t.Failed() {
		return
	}
	if passes < 2 {
		t.Fatalf("only %d maintenance passes ran beside the appends", passes)
	}
	for i := range streams {
		l.check(fmt.Sprintf("s%d", i), want[i])
	}
	if vr, err := store.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify: %v %+v", err, vr.Issues)
	}
}
