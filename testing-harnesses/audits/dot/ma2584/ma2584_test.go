package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type ma2584Wire struct{ export, commit, describe, importBytes int64 }
type ma2584Peer struct {
	mu     sync.Mutex
	counts ma2584Wire
}

func (p *ma2584Peer) wrap(next http.Handler, delay time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		switch r.URL.Path {
		case zeros3AuthExportPath:
			p.counts.export++
		case zeros3AuthImportPath:
			p.counts.commit++
			p.counts.importBytes += r.ContentLength
		case zeros3SyncObjectPath:
			p.counts.describe++
		}
		p.mu.Unlock()
		time.Sleep(delay)
		next.ServeHTTP(w, r)
	})
}
func TestMA2584BoundedAuthorityTransfer(t *testing.T) {
	df40LegacyForms(t, "control uses authority closures that current stores can read")
	src := authMigratedLab(t)
	src.reclaim()
	want := src.want["k3"]
	targetSHA := sha256.Sum256(want)
	target := mustLoad(t, src.s, targetSHA)
	if len(target.Bases) == 0 {
		t.Fatal("native authority source has no base")
	}
	base := target.Bases[0].SHA
	var baseBytes []byte
	for _, value := range src.want {
		if sha256.Sum256(value) == base {
			baseBytes = value
			break
		}
	}
	if baseBytes == nil {
		t.Fatal("missing original base bytes")
	}
	var wire bytes.Buffer
	mustOK(t, src.s.ExportAuthorityClosure(base, &wire))
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	const n = 12
	for _, delay := range []time.Duration{0, 12 * time.Millisecond} {
		for rep := range 2 {
			for q := range 3 {
				workers := 1 << ((q + rep) % 3)
				dst := newAuthLab(t)
				mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
				for i := range n {
					dst.put(fmt.Sprintf("k%03d", i), baseBytes)
				}
				var sb, db ma2584Peer
				source := httptest.NewServer(sb.wrap(NewServer(src.s, creds, defaultRegion), delay))
				dest := httptest.NewServer(db.wrap(NewServer(dst.s, creds, defaultRegion), delay))
				cfg := replicateConfig{
					Source:          syncClientConfig{Endpoint: source.URL, Bucket: "b", Key: "k3", Creds: creds, Region: defaultRegion, HTTPClient: source.Client()},
					Dest:            syncClientConfig{Endpoint: dest.URL, Bucket: "b", Creds: creds, Region: defaultRegion, HTTPClient: dest.Client()},
					PreferAuthority: true,
				}
				var stats [n]syncStats
				var errs [n]error
				start := time.Now()
				err := forEachBounded(n, workers, func(i int) error {
					p := cfg
					p.Dest.Key = fmt.Sprintf("k%03d", i)
					stats[i], errs[i] = replicateObject(p)
					return nil // collect every independent target's result
				})
				elapsed := time.Since(start)
				mustOK(t, err)
				var authority, probe, upload int64
				var stale int
				var repairNS time.Duration
				for i, st := range stats {
					key := fmt.Sprintf("k%03d", i)
					if errs[i] != nil {
						if workers == 1 || !strings.Contains(errs[i].Error(), "authority: stale generation") {
							t.Fatal("unexpected initial authority outcome", errs[i])
						}
						stale++
						_, before, err := dst.s.GetObject("b", key)
						mustOK(t, err)
						h, cur, err := dst.s.ListVersions("b", key)
						mustOK(t, err)
						if cur == nil || len(h) != 0 || !bytes.Equal(before, baseBytes) {
							t.Fatalf("%s stale closure unexpectedly changed the base or history", key)
						}
						// Recovery is only on this owned fixture with the base verified
						// unchanged. Don't imply arbitrary conflict retries are safe.
						retry := cfg
						retry.Dest.Key = key
						start := time.Now()
						recovered, err := replicateObject(retry)
						repairNS += time.Since(start)
						mustOK(t, err)
						st.AuthorityBytes += recovered.AuthorityBytes
						st.AuthorityProbeBytes += recovered.AuthorityProbeBytes
						st.UploadedBytes += recovered.UploadedBytes
					}
					_, data, err := dst.s.GetObject("b", key)
					mustOK(t, err)
					if !bytes.Equal(want, data) {
						t.Fatalf("%s changed byte identity", key)
					}
					hist, cur, err := dst.s.ListVersions("b", key)
					mustOK(t, err)
					if cur == nil || len(hist) != 1 {
						t.Fatalf("%s changed visible version history (%d)", key, len(hist))
					}
					authority += st.AuthorityBytes
					probe += st.AuthorityProbeBytes
					upload += st.UploadedBytes
				}
				source.Close()
				dest.Close()
				sb.mu.Lock()
				sourceWire := sb.counts
				sb.mu.Unlock()
				db.mu.Lock()
				destinationWire := db.counts
				db.mu.Unlock()
				if authority <= 0 || sourceWire.export == 0 || destinationWire.commit == 0 {
					t.Fatal("did not exercise signed native authority transport")
				}
				t.Logf("MA2584 rtt_ms=%d rep=%d workers=%d objects=%d first_ns=%d serial_repair_ns=%d stale=%d export=%d import=%d authority=%d probe=%d upload=%d source_describe=%d dest_describe=%d measured_import=%d", delay.Milliseconds(), rep, workers, n, elapsed.Nanoseconds(), repairNS.Nanoseconds(), stale, sourceWire.export, destinationWire.commit, authority, probe, upload, sourceWire.describe, destinationWire.describe, destinationWire.importBytes)
			}
		}
	}
}
