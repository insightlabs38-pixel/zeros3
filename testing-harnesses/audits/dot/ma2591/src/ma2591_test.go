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

type ma2591Cohort struct {
	src                 *authLab
	want, base, closure []byte
	bodyID, baseID      [32]byte
}

func newMA2591Cohort(t *testing.T, base []byte, offset int) ma2591Cohort {
	l := newAuthLab(t)
	l.put("a-base", base)
	want := bytes.Clone(base)
	for i := offset; i < offset+512; i++ {
		want[i] ^= byte((i & 127) + 1)
	}
	l.put("k3", want)
	l.put("twin", want)
	l.migrate(AuthPolicy{MinSaving: .05})
	l.reclaim()
	sha, baseID := sha256.Sum256(want), sha256.Sum256(base)
	rr := mustLoad(t, l.s, sha)
	if len(rr.Bases) == 0 || rr.Bases[0].SHA != baseID {
		t.Fatal("fixture did not choose expected common physical base", offset, len(rr.Bases))
	}
	var native bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(baseID, &native))
	return ma2591Cohort{l, want, base, native.Bytes(), sha, baseID}
}

func TestMA2591AuthoritySharedBaseCohorts(t *testing.T) {
	df40LegacyForms(t, "control uses native authority closures")
	base := genRandomBytes(259100, 1_000_000)
	c := []ma2591Cohort{newMA2591Cohort(t, base, 41000), newMA2591Cohort(t, base, 780000)}
	if c[0].bodyID == c[1].bodyID || c[0].baseID != c[1].baseID {
		t.Fatal("wrong shared-dependency fixture")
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
				if i == 0 {
					mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(q.closure)))
				}
				sources[i] = httptest.NewServer(sw[i].wrap(NewServer(q.src.s, creds, defaultRegion), delay))
			}
			for i := range n {
				dst.put(fmt.Sprintf("k%03d", i), c[i%2].base)
			}
			dest := httptest.NewServer(dw.wrap(NewServer(dst.s, creds, defaultRegion), delay))
			var errs [n]error
			var stats [n]syncStats
			run := func(i int) {
				src := sources[i%2]
				cfg := replicateConfig{
					Source:          syncClientConfig{Endpoint: src.URL, Bucket: "b", Key: "k3", Creds: creds, Region: defaultRegion, HTTPClient: src.Client()},
					Dest:            syncClientConfig{Endpoint: dest.URL, Bucket: "b", Key: fmt.Sprintf("k%03d", i), Creds: creds, Region: defaultRegion, HTTPClient: dest.Client()},
					PreferAuthority: true,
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
			t.Logf("MA2591 rep=%d mode=%s objects=%d stale=%d total_ns=%d repair_ns=%d source_exports=%d imports=%d actual_import=%d dest_describe=%d", rep, mode, n, stale, elapsed.Nanoseconds()+(retry-includedRetries).Nanoseconds(), retry.Nanoseconds(), exports, actual.commit, actual.importBytes, actual.describe)
		}
	}
}
