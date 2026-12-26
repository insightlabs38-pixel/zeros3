package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
)

type capture1577 struct {
	http.ResponseWriter
	n *atomic.Int64
}

func (w capture1577) Write(p []byte) (int, error) {
	n, e := w.ResponseWriter.Write(p)
	w.n.Add(int64(n))
	return n, e
}
func unique1577(d syncObjectDescriptor) []syncChunkDescriptor {
	var out []syncChunkDescriptor
	seen := map[string]int64{}
	for _, c := range d.Chunks {
		if n, ok := seen[c.SHA256]; ok {
			if n != c.Length {
				panic("invalid observed roster")
			}
			continue
		}
		seen[c.SHA256] = c.Length
		out = append(out, c)
	}
	return out
}
func basisID1577(d syncObjectDescriptor, rows []syncChunkDescriptor) [32]byte {
	h := sha256.New()
	h.Write([]byte("zeros3 roster reference 1577\x00"))
	for _, s := range []string{d.Bucket, d.Key, d.VersionID} {
		h.Write(binary.AppendUvarint(nil, uint64(len(s))))
		h.Write([]byte(s))
	}
	for _, r := range rows {
		b, e := hex.DecodeString(r.SHA256)
		if e != nil || len(b) != 32 {
			panic("invalid authentic digest")
		}
		h.Write(b)
		h.Write(binary.AppendUvarint(nil, uint64(r.Length)))
	}
	return [32]byte(h.Sum(nil))
}
func rosterFrame1577(t *testing.T, d syncObjectDescriptor, want []syncChunkDescriptor) (int, int) {
	rows := unique1577(d)
	id := basisID1577(d, rows)
	m := map[syncChunkDescriptor]int{}
	for i, c := range rows {
		m[c] = i
	}
	wire := append([]byte(nil), id[:]...)
	wire = binary.AppendUvarint(wire, uint64(len(want)))
	hits := 0
	for _, c := range want {
		if j, ok := m[c]; ok {
			wire = append(wire, 0)
			wire = binary.AppendUvarint(wire, uint64(j))
			hits++
		} else {
			v, e := hex.DecodeString(c.SHA256)
			if e != nil || len(v) != 32 {
				t.Fatal("verified digest", e)
			}
			wire = append(wire, 1)
			wire = append(wire, v...)
			wire = binary.AppendUvarint(wire, uint64(c.Length))
		}
	}
	// Exact bounded synthetic packet decoder; this is not exposed on a server.
	if !bytes.Equal(wire[:32], id[:]) {
		t.Fatal("identity")
	}
	p := wire[32:]
	count, k := binary.Uvarint(p)
	if k <= 0 || count != uint64(len(want)) {
		t.Fatal("count")
	}
	p = p[k:]
	got := make([]syncChunkDescriptor, 0, count)
	for i := uint64(0); i < count; i++ {
		tag := p[0]
		p = p[1:]
		if tag == 0 {
			v, n := binary.Uvarint(p)
			if n <= 0 || v >= uint64(len(rows)) {
				t.Fatal("ordinal")
			}
			got = append(got, rows[v])
			p = p[n:]
		} else if tag == 1 {
			sha := hex.EncodeToString(p[:32])
			p = p[32:]
			v, n := binary.Uvarint(p)
			if n <= 0 {
				t.Fatal("length")
			}
			got = append(got, syncChunkDescriptor{SHA256: sha, Length: int64(v)})
			p = p[n:]
		} else {
			t.Fatal("tag")
		}
	}
	if len(p) != 0 || !slices.Equal(got, want) {
		t.Fatal("exact ordinary native negotiation descriptor reconstruction")
	}
	return len(wire), hits
}
func TestBacklogPeerRoster1577(t *testing.T) {
	src, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	dst, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer dst.Close()
	for _, s := range []*Store{src, dst} {
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
	}
	cred := Credentials{AccessKeyID: "LOCAL1577", SecretAccessKey: "OwnedRosterReferenceOnly"}
	a := httptest.NewServer(NewServer(src, cred, "us-east-1"))
	defer a.Close()
	server := NewServer(dst, cred, "us-east-1")
	var descBytes, descCalls, negBytes, negCalls atomic.Int64
	b := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == zeros3SyncObjectPath && r.Method == "GET" {
			descCalls.Add(1)
			server.ServeHTTP(capture1577{w, &descBytes}, r)
			return
		}
		if r.URL.Path == zeros3BulkNegotiatePath && r.Method == "POST" {
			negCalls.Add(1)
			negBytes.Add(r.ContentLength)
		}
		server.ServeHTTP(w, r)
	}))
	defer b.Close()
	sc := syncClientConfig{Endpoint: a.URL, Bucket: "b", Key: "object", Creds: cred, Region: "us-east-1", Out: io.Discard, Workers: 2}
	dc := sc
	dc.Endpoint = b.URL
	var previous syncObjectDescriptor
	var retainedIDs []string
	paths := []string{"/tmp/zs-base179/zeros3.go", "/tmp/zs-base183/zeros3.go", "/tmp/zs-base187/zeros3.go", "/tmp/zs-base191/zeros3.go", "/tmp/zs-base195/zeros3.go", filepath.Join(runtime.GOROOT(), "bin", "go")}
	for i, path := range paths {
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = src.PutObject("b", "object", data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		cfg := replicateConfig{Source: sc, Dest: dc, Out: io.Discard, Workers: 2, IfUnchanged: true}
		descCalls.Store(0)
		descBytes.Store(0)
		negBytes.Store(0)
		negCalls.Store(0)
		ordinary, e := planReplication(cfg)
		if e != nil {
			t.Fatal("ordinary native signed plan", e)
		}
		ordinaryDesc, ordinaryDescBytes, ordinaryNeg := descCalls.Load(), descBytes.Load(), negBytes.Load()
		cfg.authPrefix = true
		descCalls.Store(0)
		descBytes.Store(0)
		negBytes.Store(0)
		negCalls.Store(0)
		p, e := planReplication(cfg)
		if e != nil {
			t.Fatal("existing destination descriptor signed plan", e)
		}
		if !slices.Equal(ordinary.plan.unique, p.plan.unique) || !maps.Equal(ordinary.missing, p.missing) {
			t.Fatal("existing plan response parity")
		}
		caps, ok := bulkCapsOf(p.destDiscovery)
		if !ok {
			t.Fatal("real bulk capability")
		}
		var stock, warm, hits int
		for j := 0; j < len(p.plan.unique); j += caps.maxRecords {
			batch := p.plan.unique[j:min(j+caps.maxRecords, len(p.plan.unique))]
			pkt, e := encodeBulkDescriptors(bulkKindNegotiate, batch)
			if e != nil {
				t.Fatal(e)
			}
			stock += len(pkt)
			if p.destDesc != nil {
				n, h := rosterFrame1577(t, *p.destDesc, batch)
				warm += n
				hits += h
			}
		}
		if int64(stock) != negBytes.Load() || int64(stock) != ordinaryNeg {
			t.Fatal("actual native bulk request bytes", stock, negBytes.Load(), ordinaryNeg)
		}
		if i > 0 {
			if p.destDesc == nil || p.destDesc.VersionID != previous.VersionID || basisID1577(*p.destDesc, unique1577(*p.destDesc)) != basisID1577(previous, unique1577(previous)) {
				t.Fatal("actual previous committed descriptor unavailable")
			}
		} else if p.destDesc != nil {
			t.Fatal("unexpected cold descriptor")
		}
		t.Logf("roster1577 revision=%d source=%x unique=%d prior=%d hits=%d actual_native_bytes=%d hypothetical_warm_bytes=%d ordinary_desc_calls=%d ordinary_desc_bytes=%d existing_authority_desc_calls=%d descriptor_bytes=%d native_missing=%d native_batches=%d", i, sha256.Sum256(data), len(p.plan.unique), len(unique1577(previous)), hits, stock, warm, ordinaryDesc, ordinaryDescBytes, descCalls.Load(), descBytes.Load(), len(p.missing), negCalls.Load())
		if _, e = executeReplicationPlan(p); e != nil {
			t.Fatal("actual native commit", e)
		}
		_, got, e := dst.GetObject("b", "object")
		if e != nil || !bytes.Equal(got, data) {
			t.Fatal("exact actual replicated original", e)
		}
		current, e := requestSyncDescriptor(dc, false, false, "")
		if e != nil {
			t.Fatal(e)
		}
		if i > 0 {
			hist, _, e := dst.ListVersions("b", "object")
			if e != nil {
				t.Fatal(e)
			}
			available := false
			for _, r := range hist {
				if r.manifestUUID != previous.VersionID {
					continue
				}
				d, e := requestSyncDescriptor(dc, false, false, r.versionID)
				if e != nil || !slices.Equal(unique1577(d), unique1577(previous)) {
					t.Fatal("exact retained prior roster", e)
				}
				retainedIDs = append(retainedIDs, r.versionID)
				available = true
				break
			}
			if !available {
				t.Fatal("actual prior commit not retained", i)
			}
		}
		previous = current
	}
	zero := 0
	pr, e := dst.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "object", KeepLast: &zero})
	if e != nil {
		t.Fatal(e)
	}
	if e = dst.ApplyHistoryPrune(&pr); e != nil {
		t.Fatal(e)
	}
	for _, id := range retainedIDs {
		if _, e = requestSyncDescriptor(dc, false, false, id); !errors.Is(e, errSyncDescriptorMissing) {
			t.Fatal("actual prior roster expiry after ordinary prune", e)
		}
	}
	t.Logf("roster1577 retained=%d pruned=%d expired_exact=%d", len(retainedIDs), len(pr.Versions), len(retainedIDs))
	for _, s := range []*Store{src, dst} {
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("native deep", e, v.Issues)
		}
	}
}
