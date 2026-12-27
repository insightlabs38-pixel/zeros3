package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type tailScan2281 struct {
	seen        map[int]bool
	calls, wire int64
}

func TestBacklogLogDriveBoundedTail2281(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("drive2281"))
	cred := Credentials{AccessKeyID: "LOCAL2281", SecretAccessKey: "NativeTailReference"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Bucket: "drive2281", Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	key := func(i int) string { return fmt.Sprintf("drive/%d/%020d", i%3, i) }
	body := func(i int) []byte { off := (i * 22597) % (len(raw) - 128); return raw[off : off+128] }
	write := func(i int) {
		_, e := s.PutObject("drive2281", key(i), body(i), "application/octet-stream", nil)
		must(e)
	}
	scan := func(after int) tailScan2281 {
		out := tailScan2281{seen: map[int]bool{}}
		for stripe := 0; stripe < 3; stripe++ {
			prefix := fmt.Sprintf("drive/%d/", stripe)
			token := ""
			for {
				q := url.Values{"list-type": {"2"}, "max-keys": {"1000"}, "prefix": {prefix}}
				if token != "" {
					q.Set("continuation-token", token)
				} else if after >= 0 {
					q.Set("start-after", fmt.Sprintf("%s%020d", prefix, after))
				}
				resp, b, e := cfg.signAndDo(ctx, http.MethodGet, "/drive2281?"+q.Encode(), nil, nil)
				must(e)
				if resp.StatusCode != 200 {
					t.Fatal(resp.StatusCode)
				}
				out.calls++
				out.wire += int64(len(b))
				var l listBucketResult
				must(xml.Unmarshal(b, &l))
				for _, x := range l.Contents {
					i, e := strconv.Atoi(strings.TrimPrefix(x.Key, prefix))
					must(e)
					if i%3 != stripe || i <= after || out.seen[i] {
						t.Fatal("exact key enumeration", i)
					}
					out.seen[i] = true
				}
				if !l.IsTruncated {
					break
				}
				token = l.NextContinuationToken
				if token == "" {
					t.Fatal("continuation")
				}
			}
		}
		return out
	}
	checkBytes := func(i int) {
		r, b, e := cfg.signAndDo(ctx, http.MethodGet, syncObjectPath("drive2281", key(i)), nil, nil)
		must(e)
		if r.StatusCode != 200 || !bytes.Equal(b, body(i)) {
			t.Fatal("actual source bytes", i, r.StatusCode)
		}
	}
	// Initial independently verified contiguous immutable prefix; the window
	// is derived from a private previously known prefix, not guessed from LIST.
	const first = 4096
	for i := 0; i < first; i++ {
		write(i)
	}
	initial := scan(-1)
	if len(initial.seen) != first {
		t.Fatal("initial coverage")
	}
	digest := sha256.New()
	for i := 0; i < first; i++ {
		if !initial.seen[i] {
			t.Fatal("initial gap")
		}
		checkBytes(i)
		digest.Write(body(i))
	}
	certified := first
	t.Logf("actual independently verified prefix entries=%d digest=%x listbytes=%d calls=%d", first, digest.Sum(nil), initial.wire, initial.calls)
	for wave := 0; wave < 4; wave++ {
		n := 96
		gap := 11 + wave*17
		// Deterministic reordered writes bounded by the current reserved window.
		// Nothing beyond the window can be named; the source is exclusively owned.
		for j := n - 1; j >= 0; j-- {
			if j != gap {
				write(certified + j)
			}
		}
		for phase := 0; phase < 2; phase++ {
			if phase == 1 {
				write(certified + gap)
			}
			start := time.Now()
			whole := scan(-1)
			stockTime := time.Since(start)
			start = time.Now()
			tail := scan(certified - 1)
			boundedTime := time.Since(start)
			// Every returned tail entry must equal the full reference; prior keys
			// are independently verified and immutable by this fixture's contract.
			for i := range whole.seen {
				if i >= certified && !tail.seen[i] {
					t.Fatal("missing suffix", i)
				}
			}
			for i := range tail.seen {
				if !whole.seen[i] || i < certified || i >= certified+n {
					t.Fatal("window", i)
				}
				checkBytes(i)
			}
			fullHead := 0
			for whole.seen[fullHead] {
				fullHead++
			}
			h := certified
			for tail.seen[h] {
				h++
			}
			if h != fullHead || phase == 0 && h != certified+gap || phase == 1 && h != certified+n {
				t.Fatal("exact first absent", h, fullHead)
			}
			t.Logf("wave=%d phase=%d head=%d full_entries=%d tail_entries=%d full_wire=%d tail_wire=%d full_calls=%d tail_calls=%d full_wall=%s tail_wall=%s", wave, phase, h, len(whole.seen), len(tail.seen), whole.wire, tail.wire, whole.calls, tail.calls, stockTime, boundedTime)
		}
		certified += n
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
