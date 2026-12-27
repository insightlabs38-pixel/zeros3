//go:build df224lab

package main

// DF224 lab: a consumer of a bucket that follows 40 real changes of a source tree (this repository's own history), by the
// change feed, by listing and comparing, and by a snapshot of the feed; latency of a waiting reader; journal kept per change;
// pages inside a large transaction with and without the reading of its parts again; PUTs of the build against itself.
// go test -tags df224lab -run '^TestDF224Lab' -v -timeout 2h .   DF224_REPO=dir of a git checkout (default: this one)

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type df224LabEnv struct {
	t   *testing.T
	s   *Store
	cfg syncClientConfig
}

func newDF224LabEnv(t *testing.T) *df224LabEnv {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	srv := NewServer(s, Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}, "us-east-1")
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	cfg := syncClientConfig{Endpoint: ts.URL, Region: "us-east-1", Creds: Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}}
	return &df224LabEnv{t: t, s: s, cfg: cfg}
}

func (e *df224LabEnv) do(method, path string, body []byte) []byte {
	e.t.Helper()
	resp, b, err := e.cfg.signAndDoLimit(context.Background(), method, path, body, nil, 1<<30)
	if err != nil || resp.StatusCode/100 != 2 {
		e.t.Fatalf("%s %s: %v %d %.300s", method, path, err, resp.StatusCode, b)
	}
	return b
}

// git returns the output of a git command in the repository.
func df224Git(t *testing.T, repo string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %q: %v", args, err)
	}
	return out
}

type df224Change struct {
	key  string
	etag string // "" for a removal
}

func df224Set(l []df224Change) string {
	slices.SortFunc(l, func(a, b df224Change) int { return strings.Compare(a.key, b.key) })
	var b strings.Builder
	for _, c := range l {
		fmt.Fprintf(&b, "%s=%s\n", c.key, c.etag)
	}
	return b.String()
}

// listAll is what a consumer of S3 lists: every key with its ETag; bytes and requests are what it cost.
func (e *df224LabEnv) listAll(bucket string) (m map[string]string, bytes int64, requests int) {
	m = map[string]string{}
	token := ""
	for {
		q := url.Values{"list-type": {"2"}, "max-keys": {"1000"}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		b := e.do("GET", "/"+bucket+"?"+q.Encode(), nil)
		bytes, requests = bytes+int64(len(b)), requests+1
		var r struct {
			Contents []struct{ Key, ETag string }
			Next     string `xml:"NextContinuationToken"`
		}
		mustOK(e.t, xml.Unmarshal(b, &r))
		for _, c := range r.Contents {
			m[c.Key] = strings.Trim(c.ETag, `"`)
		}
		if token = r.Next; token == "" {
			return m, bytes, requests
		}
	}
}

func df224Diff(old, now map[string]string) (out []df224Change) {
	for k, v := range now {
		if old[k] != v {
			out = append(out, df224Change{k, v})
		}
	}
	for k := range old {
		if _, ok := now[k]; !ok {
			out = append(out, df224Change{k, ""})
		}
	}
	return out
}

// feed reads pages from cursor to the end; bytes and requests are what it cost.
func (e *df224LabEnv) feed(q ChangesQuery) (out []df224Change, end ChangesEnd, bytes int64, requests int) {
	for {
		v := url.Values{"bucket": {q.Bucket}}
		if q.After != "" {
			v.Set("after", q.After)
		}
		if q.Snapshot {
			v.Set("snapshot", "1")
		}
		b := e.do("GET", zeros3ChangesPath+"?"+v.Encode(), nil)
		bytes, requests = bytes+int64(len(b)), requests+1
		var err error
		_, end, err = changesDecode(strings.NewReader(string(b)), func(ev *ChangeEvent) error {
			switch ev.Op {
			case "put", "have":
				out = append(out, df224Change{ev.Key, ev.New.ETag})
			case "delete":
				out = append(out, df224Change{ev.Key, ""})
			}
			return nil
		})
		mustOK(e.t, err)
		if q.After = end.Cursor; !end.More || q.Snapshot {
			return out, end, bytes, requests
		}
	}
}

// last keeps a key's last change of a page.
func df224Last(l []df224Change) []df224Change {
	m := map[string]string{}
	for _, c := range l {
		m[c.key] = c.etag
	}
	out := make([]df224Change, 0, len(m))
	for k, v := range m {
		out = append(out, df224Change{k, v})
	}
	return out
}

func df224Median(d []time.Duration) time.Duration {
	slices.Sort(d)
	return d[len(d)/2]
}

func TestDF224LabFollow(t *testing.T) {
	repo := os.Getenv("DF224_REPO")
	if repo == "" {
		repo = "."
	}
	commits := strings.Fields(string(df224Git(t, repo, "log", "--format=%H", "-n", "41", "--reverse", "--first-parent", "origin/research/next")))
	e := newDF224LabEnv(t)
	e.do("PUT", "/repo", nil)
	// Generation 0: the whole tree.
	t0 := time.Now()
	var loaded int64
	for _, line := range strings.Split(strings.TrimSpace(string(df224Git(t, repo, "ls-tree", "-r", "--name-only", commits[0]))), "\n") {
		b := df224Git(t, repo, "show", commits[0]+":"+line)
		e.do("PUT", "/repo/"+expS3Escape(line), b)
		loaded += int64(len(b))
	}
	t.Logf("generation 0: %d MB in %s", loaded/1e6, time.Since(t0).Round(time.Millisecond))
	listing, _, _ := e.listAll("repo")
	_, head, _, _ := e.feed(ChangesQuery{Bucket: "repo", Snapshot: true})
	cursor := head.Cursor
	startEnd, _ := e.s.journalEnd()
	fmt.Printf("transition files_changed feed_bytes feed_req feed_ms(3) list_bytes list_req list_ms(3) snap_bytes snap_ms(3) feed_aa_ms\n")
	var sumFeed, sumList, sumSnap int64
	var events int
	for i := 1; i < len(commits); i++ {
		for _, ln := range strings.Split(strings.TrimSpace(string(df224Git(t, repo, "diff", "--no-renames", "--name-status", commits[i-1], commits[i]))), "\n") {
			if ln == "" {
				continue
			}
			f := strings.SplitN(ln, "\t", 2)
			if f[0] == "D" {
				e.do("DELETE", "/repo/"+expS3Escape(f[1]), nil)
			} else {
				e.do("PUT", "/repo/"+expS3Escape(f[1]), df224Git(t, repo, "show", commits[i]+":"+f[1]))
			}
		}
		// Each way three times, in rotated order; the feed a fourth time for A/A.
		var feedT, listT, snapT, aaT []time.Duration
		var fc, lc, sc []df224Change
		var fb, lb, sb int64
		var freq, lreq int
		var fend ChangesEnd
		var now map[string]string
		ways := []func(){
			func() {
				t0 := time.Now()
				c, end, b, r := e.feed(ChangesQuery{Bucket: "repo", After: cursor})
				feedT, fc, fb, freq, fend = append(feedT, time.Since(t0)), df224Last(c), b, r, end
			},
			func() {
				t0 := time.Now()
				m, b, r := e.listAll("repo")
				listT, lc, lb, lreq, now = append(listT, time.Since(t0)), df224Diff(listing, m), b, r, m
			},
			func() {
				t0 := time.Now()
				c, _, b, _ := e.feed(ChangesQuery{Bucket: "repo", Snapshot: true})
				m := map[string]string{}
				for _, x := range c {
					m[x.key] = x.etag
				}
				snapT, sc, sb = append(snapT, time.Since(t0)), df224Diff(listing, m), b
			},
		}
		for round := range 3 {
			for j := range ways {
				ways[(j+round+i)%3]()
			}
		}
		t0 := time.Now()
		e.feed(ChangesQuery{Bucket: "repo", After: cursor})
		aaT = append(aaT, time.Since(t0))
		if a, b, c := df224Set(fc), df224Set(lc), df224Set(sc); a != b || b != c {
			t.Fatalf("transition %d: the feed, the listing and the snapshot disagree:\n%s\n%s\n%s", i, a, b, c)
		}
		events += len(fc)
		cursor, listing = fend.Cursor, now
		sumFeed, sumList, sumSnap = sumFeed+fb, sumList+lb, sumSnap+sb
		fmt.Printf("%d %d %d %d %.2f %d %d %.2f %d %.2f %.2f\n", i, len(fc), fb, freq, ms(df224Median(feedT)), lb, lreq, ms(df224Median(listT)), sb, ms(df224Median(snapT)), ms(aaT[0]))
	}
	end, _ := e.s.journalEnd()
	fmt.Printf("sum feed_bytes %d list_bytes %d snap_bytes %d; journal %d bytes for %d changed keys (%.0f B each)\n", sumFeed, sumList, sumSnap, end-startEnd, events, float64(end-startEnd)/float64(max(events, 1)))
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// A reader that waits at the end, beside a writer: from the acknowledgement of a PUT to its event.
func TestDF224LabLatency(t *testing.T) {
	e := newDF224LabEnv(t)
	e.do("PUT", "/b", nil)
	_, head, _, _ := e.feed(ChangesQuery{Bucket: "b", Snapshot: true})
	const n = 300
	var mu sync.Mutex
	acked := map[string]time.Time{}
	var lat []time.Duration
	done := make(chan struct{})
	go func() {
		defer close(done)
		cursor := head.Cursor
		for len(lat) < n {
			v := url.Values{"after": {cursor}, "wait": {"10"}, "bucket": {"b"}}
			b := e.do("GET", zeros3ChangesPath+"?"+v.Encode(), nil)
			at := time.Now()
			_, end, err := changesDecode(strings.NewReader(string(b)), func(ev *ChangeEvent) error {
				mu.Lock()
				defer mu.Unlock()
				if a, ok := acked[ev.Key]; ok {
					lat = append(lat, at.Sub(a))
				} else {
					lat = append(lat, 0) // read before its writer saw the acknowledgement
				}
				return nil
			})
			mustOK(t, err)
			cursor = end.Cursor
		}
	}()
	for i := range n {
		key := fmt.Sprintf("k%04d", i)
		e.do("PUT", "/b/"+key, []byte(key))
		mu.Lock()
		acked[key] = time.Now()
		mu.Unlock()
		time.Sleep(time.Duration(i%7) * 3 * time.Millisecond)
	}
	<-done
	slices.Sort(lat)
	fmt.Printf("latency from acknowledgement to event, %d PUTs: p50 %.2f ms p90 %.2f p99 %.2f max %.2f\n", n, ms(lat[n/2]), ms(lat[n*9/10]), ms(lat[n*99/100]), ms(lat[n-1]))
}

// Pages of 1000 in a transaction of 100,000 rows: reading its parts again from the start each page, or from the part that
// holds the cursor.
func TestDF224LabLarge(t *testing.T) {
	e := newDF224LabEnv(t)
	e.do("PUT", "/b", nil)
	_, head, _, _ := e.feed(ChangesQuery{Bucket: "b", Snapshot: true})
	var do []TransactionChange
	for i := range 100000 {
		x := fmt.Sprint(i)
		do = append(do, TransactionChange{Put: fmt.Sprintf("s3://b/k/%06d", i), Text: &x})
	}
	t0 := time.Now()
	_, err := e.s.Transact(context.Background(), TransactionRequest{Do: do})
	mustOK(t, err)
	t.Logf("transaction: %s", time.Since(t0))
	for _, skip := range []bool{true, false, true, false} {
		changesSkipParts = skip
		cursor := head.Cursor
		pages, events := 0, 0
		var scanned, sent int64
		var per []time.Duration
		t0 := time.Now()
		for {
			v := url.Values{"after": {cursor}, "limit": {"1000"}}
			t1 := time.Now()
			b := e.do("GET", zeros3ChangesPath+"?"+v.Encode(), nil)
			per = append(per, time.Since(t1))
			_, end, err := changesDecode(strings.NewReader(string(b)), func(*ChangeEvent) error { events++; return nil })
			mustOK(t, err)
			pages, scanned, sent, cursor = pages+1, scanned+end.Scanned, sent+int64(len(b)), end.Cursor
			if !end.More {
				break
			}
		}
		fmt.Printf("skip parts %v: %d pages, %d events, %s in all, page p50 %.1f ms max %.1f ms, journal read %d MB, sent %d MB\n",
			skip, pages, events, time.Since(t0).Round(time.Millisecond), ms(df224Median(slices.Clone(per))), ms(slices.Max(per)), scanned>>20, sent>>20)
	}
	changesSkipParts = true
}

// The journal a change feed reads is the journal the store keeps: what -changes-keep costs where folds would take it.
func TestDF224LabKeep(t *testing.T) {
	for _, keep := range []int64{0, 1 << 20, 4 << 20} {
		e := newDF224LabEnv(t)
		e.s.changesKeep.Store(keep)
		e.do("PUT", "/b", nil)
		body := bytes.Repeat([]byte("x"), 100)
		for i := range 60000 {
			e.do("PUT", fmt.Sprintf("/b/k%03d", i%500), body)
			if i%5000 == 4999 {
				if _, err := e.s.maintainJournalSeal(1); err != nil {
					t.Fatal(err)
				}
			}
		}
		st, err := e.s.ChangesStatus()
		mustOK(t, err)
		d := e.s.journal.log.st.Load().desc
		var stored int64
		for _, m := range d.Segs {
			stored += m.Size
		}
		fmt.Printf("keep %d: journal %d B logical, history stored %d B, feed retained %d B from commit %d of %d\n", keep, e.s.journal.writeOffset, stored, st.Retained, st.Oldest, st.Head)
	}
}
