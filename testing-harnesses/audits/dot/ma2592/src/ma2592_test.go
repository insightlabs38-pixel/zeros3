package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type ma2592Cohort struct {
	src                 *authLab
	want, base, closure []byte
	bodyID, baseID      [32]byte
}

func newMA2592Cohort(t *testing.T, seed uint64) ma2592Cohort {
	l := authHistoryLab(t, seed, 4, 1_000_000)
	l.migrate(AuthPolicy{MinSaving: .05})
	l.reclaim()
	want := l.want["k3"]
	sha := sha256.Sum256(want)
	rr := mustLoad(t, l.s, sha)
	if len(rr.Bases) == 0 {
		t.Fatal("fixture did not produce a differential authority body", seed)
	}
	id := rr.Bases[0].SHA
	var base []byte
	for _, body := range l.want {
		if sha256.Sum256(body) == id {
			base = body
			break
		}
	}
	if base == nil {
		t.Fatal("fixture base missing", seed)
	}
	var native bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(id, &native))
	return ma2592Cohort{l, want, base, native.Bytes(), sha, id}
}
func TestMA2592AuthoritySharedDiscovery(t *testing.T) {
	df40LegacyForms(t, "control uses native authority closures")
	c := []ma2592Cohort{newMA2592Cohort(t, 121), newMA2592Cohort(t, 122)}
	if c[0].bodyID == c[1].bodyID || c[0].baseID == c[1].baseID {
		t.Fatal("not independent cohorts")
	}
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	const n = 12
	const delay = 12 * time.Millisecond
	for rep := range 3 {
		for pos := range 3 {
			mode := [...]string{"serial", "naive", "cohorts"}[(pos+rep)%3]
			var sw [2]ma2584Peer
			var dw ma2584Peer
			var sources [2]*httptest.Server
			dst := newAuthLab(t)
			for i, q := range c {
				mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(q.closure)))
				sources[i] = httptest.NewServer(sw[i].wrap(NewServer(q.src.s, creds, defaultRegion), delay))
			}
			for i := range n {
				dst.put(fmt.Sprintf("k%03d", i), c[i%2].base)
			}
			dest := httptest.NewServer(dw.wrap(NewServer(dst.s, creds, defaultRegion), delay))
			session := newSyncSession()
			for _, src := range sources {
				_, e := session.discover(syncClientConfig{Endpoint: src.URL, Bucket: "b", Creds: creds, Region: defaultRegion, HTTPClient: src.Client()})
				mustOK(t, e)
			}
			_, e := session.discover(syncClientConfig{Endpoint: dest.URL, Bucket: "b", Creds: creds, Region: defaultRegion, HTTPClient: dest.Client()})
			mustOK(t, e)
			var errs [n]error
			var stats [n]syncStats
			run := func(i int) {
				src := sources[i%2]
				cfg := replicateConfig{
					Source:          syncClientConfig{Endpoint: src.URL, Bucket: "b", Key: "k3", Creds: creds, Region: defaultRegion, HTTPClient: src.Client()},
					Dest:            syncClientConfig{Endpoint: dest.URL, Bucket: "b", Key: fmt.Sprintf("k%03d", i), Creds: creds, Region: defaultRegion, HTTPClient: dest.Client()},
					PreferAuthority: true, session: session,
				}
				stats[i], errs[i] = replicateObject(cfg)
			}
			recoverOne := func(i int) time.Duration {
				key := fmt.Sprintf("k%03d", i)
				if !strings.Contains(errs[i].Error(), "authority: stale generation") {
					t.Fatal("different initial error", errs[i])
				}
				_, orig, e := dst.s.GetObject("b", key)
				mustOK(t, e)
				h, cur, e := dst.s.ListVersions("b", key)
				mustOK(t, e)
				if cur == nil || len(h) != 0 || !bytes.Equal(orig, c[i%2].base) {
					t.Fatal("rejected key changed before retry", key)
				}
				started := time.Now()
				run(i)
				mustOK(t, errs[i])
				return time.Since(started)
			}
			first, workers, stale := 0, 4, 0
			var retry time.Duration
			if mode == "serial" {
				workers = 1
			}
			start := time.Now()
			if mode == "cohorts" {
				mustOK(t, forEachBounded(2, 2, func(i int) error { run(i); return nil }))
				for i := 0; i < 2; i++ {
					if errs[i] != nil {
						stale++
						retry += recoverOne(i)
					}
					if stats[i].AuthorityBytes <= 0 {
						t.Fatal("native leader fallback masked cohort", i)
					}
				}
				first = 2
			}
			mustOK(t, forEachBounded(n-first, workers, func(i int) error { run(i + first); return nil }))
			elapsed := time.Since(start)
			includedRetries := retry
			for i := range n {
				if errs[i] != nil {
					stale++
					retry += recoverOne(i)
				}
				key := fmt.Sprintf("k%03d", i)
				_, got, e := dst.s.GetObject("b", key)
				mustOK(t, e)
				h, cur, e := dst.s.ListVersions("b", key)
				mustOK(t, e)
				if cur == nil || len(h) != 1 || !bytes.Equal(got, c[i%2].want) {
					t.Fatal("native bytes or one-version publication changed", key)
				}
			}
			for _, p := range sources {
				p.Close()
			}
			dest.Close()
			var exports int64
			for i := range sw {
				sw[i].mu.Lock()
				exports += sw[i].counts.export
				sw[i].mu.Unlock()
			}
			dw.mu.Lock()
			actual := dw.counts
			dw.mu.Unlock()
			if exports < 2 || actual.commit < 2 {
				t.Fatal("expected both real native bodies")
			}
			t.Logf("MA2592 rep=%d mode=%s objects=%d stale=%d total_ns=%d repair_ns=%d source_exports=%d imports=%d actual_import=%d dest_describe=%d", rep, mode, n, stale, elapsed.Nanoseconds()+(retry-includedRetries).Nanoseconds(), retry.Nanoseconds(), exports, actual.commit, actual.importBytes, actual.describe)
		}
	}
}
