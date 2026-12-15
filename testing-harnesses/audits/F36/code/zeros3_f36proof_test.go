//go:build f36lab

// F36 proof freshness: what a LIST can and cannot vouch for, against an
// in-process endpoint (category 3). Run: go test -tags f36lab -run TestF36Proof -v
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// f36ProofEntry is what a full read proved about one object.
type f36ProofEntry struct {
	Size     int64
	SHA      string
	ETag     string
	At       time.Time // local clock when the read finished
	ServerAt time.Time // the endpoint's Date header on that read
}

type f36Listed struct {
	Size int64
	ETag string
	LM   time.Time
}

func f36ProveObject(t *testing.T, rs *remoteStore, key string) (f36ProofEntry, []byte) {
	t.Helper()
	var e f36ProofEntry
	var body []byte
	err := rs.do(context.Background(), "get "+key, http.MethodGet, rs.objectURL(key, ""), nil, nil, func(resp *http.Response) error {
		if resp.StatusCode != http.StatusOK {
			return remoteStatusError(resp)
		}
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		body = b
		e.ETag = resp.Header.Get("ETag")
		e.ServerAt, _ = http.ParseTime(resp.Header.Get("Date"))
		return nil
	})
	f36Must(t, err)
	s := sha256.Sum256(body)
	e.Size, e.SHA, e.At = int64(len(body)), hex.EncodeToString(s[:]), time.Now()
	return e, body
}

func f36ListETags(t *testing.T, rs *remoteStore) map[string]f36Listed {
	t.Helper()
	q := url.Values{"list-type": {"2"}, "prefix": {rs.fullKey("")}}
	var page listBucketResult
	u := strings.TrimRight(rs.cfg.Endpoint, "/") + "/" + rs.cfg.Bucket + "?" + q.Encode()
	f36Must(t, rs.do(context.Background(), "list", http.MethodGet, u, nil, nil, func(resp *http.Response) error {
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return xml.Unmarshal(b, &page)
	}))
	out := map[string]f36Listed{}
	for _, c := range page.Contents {
		lm, err := time.Parse(time.RFC3339, c.LastModified)
		f36Must(t, err)
		out[strings.TrimPrefix(c.Key, rs.keyRoot())] = f36Listed{c.Size, c.ETag, lm}
	}
	return out
}

// ruleLM is F33's contract: same size, last modified more than skew before the proof.
func ruleLM(p f36ProofEntry, l f36Listed, skew time.Duration) bool {
	return l.Size == p.Size && l.LM.Before(p.At.Add(-skew))
}

// ruleETag: same size and the same entity tag the proving read saw.
func ruleETag(p f36ProofEntry, l f36Listed) bool { return l.Size == p.Size && l.ETag == p.ETag }

// f36ListRewrite rewrites LastModified of listed keys in LIST responses.
type f36ListRewrite struct {
	mu    sync.Mutex
	shift time.Duration        // every key
	at    map[string]time.Time // key suffix -> reported time
	flip  map[string]int64     // key suffix -> body offset whose byte a GET flips
}

func (f *f36ListRewrite) hook(next http.Handler) func(w http.ResponseWriter, r *http.Request) bool {
	return func(w http.ResponseWriter, r *http.Request) bool {
		f.mu.Lock()
		shift, at, flip := f.shift, f.at, f.flip
		f.mu.Unlock()
		path := strings.TrimPrefix(r.URL.Path, "/")
		if r.Method == http.MethodGet && !strings.Contains(path, "/") && (shift != 0 || len(at) > 0) {
			rec := &f36Buffer{h: http.Header{}}
			next.ServeHTTP(rec, r)
			var page listBucketResult
			f36MustNil(xml.Unmarshal(rec.b.Bytes(), &page))
			for i, c := range page.Contents {
				lm, _ := time.Parse(time.RFC3339, c.LastModified)
				lm = lm.Add(shift)
				for k, v := range at {
					if strings.HasSuffix(c.Key, k) {
						lm = v
					}
				}
				page.Contents[i].LastModified = lm.UTC().Format("2006-01-02T15:04:05.000Z")
			}
			out, _ := xml.Marshal(page)
			for k, v := range rec.h {
				if k != "Content-Length" {
					w.Header()[k] = v
				}
			}
			w.WriteHeader(rec.code)
			w.Write(out)
			return true
		}
		if r.Method == http.MethodGet && strings.Contains(path, "/") {
			for k, off := range flip {
				if strings.HasSuffix(path, k) {
					rec := &f36Buffer{h: http.Header{}}
					next.ServeHTTP(rec, r)
					b := rec.b.Bytes()
					start := int64(0)
					if cr := rec.h.Get("Content-Range"); cr != "" {
						fmt.Sscanf(cr, "bytes %d-", &start)
					}
					if i := off - start; i >= 0 && i < int64(len(b)) {
						b[i] ^= 0x40 // silent: size, ETag and Last-Modified unchanged
					}
					for k, v := range rec.h {
						w.Header()[k] = v
					}
					w.WriteHeader(rec.code)
					w.Write(b)
					return true
				}
			}
		}
		return false
	}
}

type f36Buffer struct {
	h    http.Header
	b    bytes.Buffer
	code int
}

func (f *f36Buffer) Header() http.Header         { return f.h }
func (f *f36Buffer) Write(p []byte) (int, error) { return f.b.Write(p) }
func (f *f36Buffer) WriteHeader(c int)           { f.code = c }

func f36MustNil(err error) {
	if err != nil {
		panic(err)
	}
}

func TestF36ProofList(t *testing.T) {
	rw := &f36ListRewrite{at: map[string]time.Time{}, flip: map[string]int64{}}
	mw := &f36MW{}
	r := f36NewRemote(t, mw)
	dir := t.TempDir()
	f36Must(t, RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "proof", Region: "us-east-1"}))
	rs, err := remoteStoreFor(dir)
	f36Must(t, err)
	// The rewrite hook needs the endpoint handler itself.
	h := NewServer(r.store, Credentials{AccessKeyID: "AKIAF36LABREMOTEACCS1", SecretAccessKey: "F36LabRemoteSecretKeyForZeroS3Tests01234"}, "us-east-1")
	mw.Hook = rw.hook(h)
	rng := rand.New(rand.NewPCG(36, 1))
	put := func(key string, n int) []byte {
		b := f36Rand(rng, n)
		f36Must(t, rs.upload(context.Background(), key, bytes.NewReader(b), int64(len(b))))
		return b
	}
	keys := []string{"packs/a.pack", "packs/b.pack", "packs/c.pack", "packs/d.pack"}
	for _, k := range keys {
		put(k, 256<<10)
	}
	time.Sleep(6 * time.Second) // F33 re-reads objects written within 5 s of a proof
	proof := map[string]f36ProofEntry{}
	for _, k := range keys {
		proof[k], _ = f36ProveObject(t, rs, k)
	}
	t.Logf("server Date minus local clock on the proving reads: %v (1 s resolution)", proof[keys[0]].ServerAt.Sub(proof[keys[0]].At.Truncate(time.Second)))

	// 1. Silent corruption of a: LIST is unchanged, both rules vouch for it;
	// only a read finds it.
	rw.mu.Lock()
	rw.flip["a.pack"] = 200_000
	rw.mu.Unlock()
	l := f36ListETags(t, rs)
	a := l["packs/a.pack"]
	got, _ := f36ProveObject(t, rs, "packs/a.pack")
	t.Logf("silent corruption: ruleLM=%v ruleETag=%v fullRead=%v", ruleLM(proof["packs/a.pack"], a, 5*time.Second), ruleETag(proof["packs/a.pack"], a), got.SHA == proof["packs/a.pack"].SHA)
	if !ruleLM(proof["packs/a.pack"], a, 5*time.Second) || !ruleETag(proof["packs/a.pack"], a) || got.SHA == proof["packs/a.pack"].SHA {
		t.Fatal("expected both LIST rules to vouch and the read to fail")
	}
	// 2. b replaced by a same-size object whose multipart upload began before
	// the proof: S3 reports the initiation time as LastModified (User Guide,
	// system-defined metadata). Modelled by reporting that time in LIST.
	put("packs/b.pack", 256<<10)
	rw.mu.Lock()
	rw.at["b.pack"] = proof["packs/b.pack"].At.Add(-time.Minute)
	rw.mu.Unlock()
	l = f36ListETags(t, rs)
	b := l["packs/b.pack"]
	t.Logf("replacement, multipart begun before the proof: ruleLM=%v ruleETag=%v", ruleLM(proof["packs/b.pack"], b, 5*time.Second), ruleETag(proof["packs/b.pack"], b))
	if !ruleLM(proof["packs/b.pack"], b, 5*time.Second) || ruleETag(proof["packs/b.pack"], b) {
		t.Fatal("expected ruleLM to vouch wrongly and ruleETag to refuse")
	}
	// 3. c replaced after the proof by a single PUT while the endpoint's clock
	// runs behind ours by d.
	put("packs/c.pack", 256<<10)
	for _, d := range []time.Duration{0, 3 * time.Second, 30 * time.Second} {
		rw.mu.Lock()
		// report the replacement as written right after the proof by an
		// endpoint whose clock runs d behind ours
		rw.shift = -d - time.Since(proof["packs/c.pack"].At)
		rw.mu.Unlock()
		l = f36ListETags(t, rs)
		c := l["packs/c.pack"]
		t.Logf("replacement after the proof, endpoint clock %v behind: ruleLM=%v ruleETag=%v", d, ruleLM(proof["packs/c.pack"], c, 5*time.Second), ruleETag(proof["packs/c.pack"], c))
		if ruleETag(proof["packs/c.pack"], c) || ruleLM(proof["packs/c.pack"], c, 5*time.Second) != (d > 5*time.Second) {
			t.Fatalf("skew %v: unexpected verdicts", d)
		}
	}
	rw.mu.Lock()
	rw.shift = 0
	rw.mu.Unlock()
	// 4. The untouched d still passes both rules.
	l = f36ListETags(t, rs)
	if !ruleLM(proof["packs/d.pack"], l["packs/d.pack"], 5*time.Second) || !ruleETag(proof["packs/d.pack"], l["packs/d.pack"]) {
		t.Fatal("untouched object refused")
	}
}

// TestF36MultipartLastModified: what ZeroS3's own endpoint reports as
// LastModified for a multipart upload that took 3 s to complete.
func TestF36MultipartLastModified(t *testing.T) {
	mw := &f36MW{}
	r := f36NewRemote(t, mw)
	var initiated time.Time
	mw.Hook = func(w http.ResponseWriter, req *http.Request) bool {
		if req.Method == http.MethodPost && req.URL.Query().Has("uploads") {
			initiated = time.Now()
		}
		if req.Method == http.MethodPost && req.URL.Query().Has("uploadId") {
			time.Sleep(3 * time.Second)
		}
		return false
	}
	dir := t.TempDir()
	f36Must(t, RemoteInit(dir, remoteConfig{Endpoint: r.url, Bucket: r.bucket, Prefix: "mp", Region: "us-east-1"}))
	rs, err := remoteStoreFor(dir)
	f36Must(t, err)
	b := f36Rand(rand.New(rand.NewPCG(1, 2)), int(remotePartBytes)+1)
	f36Must(t, rs.upload(context.Background(), "packs/m.pack", bytes.NewReader(b), int64(len(b))))
	done := time.Now()
	l := f36ListETags(t, rs)["packs/m.pack"]
	t.Logf("multipart: initiated %s, completed %s, LIST LastModified %s (ETag %s)", initiated.UTC().Format(time.RFC3339Nano), done.UTC().Format(time.RFC3339Nano), l.LM.Format(time.RFC3339Nano), l.ETag)
}
