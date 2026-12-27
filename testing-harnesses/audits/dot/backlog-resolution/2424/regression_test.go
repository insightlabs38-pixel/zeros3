package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type replicaDisclosure2424 struct {
	Series  string         `json:"series"`
	Source  string         `json:"source_store"`
	Replica string         `json:"replica_store"`
	Proofs  []ReplicaProof `json:"historical_proofs"`
}

func replicaDisclosureDigest2424(r *replicaRecord) (string, []byte, error) {
	if r.Format != replicaRecordFormat || r.Version != 1 || !validSnapshotUUID(r.Series) || r.Source == "" || r.Replica == "" || r.Source == r.Replica {
		return "", nil, fmt.Errorf("invalid record identity")
	}
	for i, p := range r.Proofs {
		if p.Generation == 0 || len(p.Commitment) != 64 || p.At.IsZero() || p.Chunks < 0 || p.Bytes < 0 || p.Since >= p.Generation || (!p.OldestRead.IsZero() && p.OldestRead.After(p.At)) || (i > 0 && r.Proofs[i-1].Generation >= p.Generation) {
			return "", nil, fmt.Errorf("invalid proof shape")
		}
	}
	b, e := json.Marshal(replicaDisclosure2424{r.Series, r.Source, r.Replica, r.Proofs})
	if e != nil {
		return "", nil, e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), b, nil
}
func TestBacklogRealReplicaDeclaration2424(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	source, e := OpenStore(t.TempDir())
	must(e)
	defer source.Close()
	dest, e := OpenStore(t.TempDir())
	must(e)
	defer dest.Close()
	c1 := Credentials{AccessKeyID: "LOCAL2424A", SecretAccessKey: "OwnedLocalSourceReplica2424"}
	c2 := Credentials{AccessKeyID: "LOCAL2424B", SecretAccessKey: "OwnedLocalDestReplica2424"}
	ss := httptest.NewServer(NewServer(source, c1, "us-east-1"))
	defer ss.Close()
	ds := httptest.NewServer(NewServer(dest, c2, "us-east-1"))
	defer ds.Close()
	r, e := source.FileTreeCreate()
	must(e)
	series := newUUIDv7()
	record := filepath.Join(t.TempDir(), "client-replica.json")
	cfg := replicaConfig{Source: syncClientConfig{Endpoint: ss.URL, Creds: c1, Region: "us-east-1", HTTPClient: ss.Client()}, Dest: syncClientConfig{Endpoint: ds.URL, Creds: c2, Region: "us-east-1", HTTPClient: ds.Client()}, Series: series, Workers: 2, Verify: "new", Record: record}
	var gens []uint64
	var oldDigest string
	for i := range 3 {
		w, e := source.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		name := fmt.Sprintf("/artifact%02d", i)
		f, e := w.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0644)
		must(e)
		body := raw[i*(256<<10) : (i+1)*(256<<10)]
		n, e := f.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("write")
		}
		must(f.Close())
		r, e = w.Commit()
		must(e)
		must(w.Close())
		req := CaptureRequest{Version: captureVersion, Series: series, New: i == 0, Operation: newUUIDv7(), Name: "local declaration proof"}
		if i == 0 {
			req.Members = []CaptureMember{{Name: "artifact", Kind: "tree", ID: r.Tree}}
		}
		cap, e := source.CaptureTake(req, nil)
		must(e)
		gens = append(gens, cap.Generation)
		result, e := updateReplica(cfg)
		must(e)
		if len(result.Checked) != 1 || result.Checked[0].Damage != 0 || result.Checked[0].Commitment != cap.Commitment {
			t.Fatal("actual checked replica", result)
		}
		h, e := dest.CaptureHistory(series)
		must(e)
		if h.at(cap.Generation) == nil || h.at(cap.Generation).Commitment != cap.Commitment {
			t.Fatal("replica capture mismatch")
		}
		rec, e := readReplicaRecord(record, series)
		must(e)
		if rec.Replica != h.StoreID || len(rec.Proofs) != i+1 || rec.newest().Generation != cap.Generation {
			t.Fatal("proof receipt", rec)
		}
		digest, doc, e := replicaDisclosureDigest2424(rec)
		must(e)
		if oldDigest != "" && digest == oldDigest {
			t.Fatal("new receipt failed to change declaration")
		}
		oldDigest = digest
		for _, s := range []string{c1.SecretAccessKey, c2.SecretAccessKey, c1.AccessKeyID, c2.AccessKeyID, ss.URL, ds.URL, record} {
			if bytes.Contains(doc, []byte(s)) {
				t.Fatal("endpoint/credential/path leakage")
			}
		}
		renamed := filepath.Join(t.TempDir(), "renamed.json")
		b, e := os.ReadFile(record)
		must(e)
		must(os.WriteFile(renamed, b, 0600))
		other, e := readReplicaRecord(renamed, series)
		must(e)
		same, _, e := replicaDisclosureDigest2424(other)
		must(e)
		if same != digest {
			t.Fatal("path dependent")
		}
		p := rec.newest()
		t.Logf("generation=%d proof_since=%d proofs=%d oldest_zero=%v bytes=%d disclosure_bytes=%d", p.Generation, p.Since, len(rec.Proofs), p.OldestRead.IsZero(), p.Bytes, len(doc))
	}
	// Direct native pruning demonstrates distinction between a historical declaration and current availability;
	// no remote configuration is inferred or installed from the disclosure.
	before, e := readReplicaRecord(record, series)
	must(e)
	old, _, e := replicaDisclosureDigest2424(before)
	must(e)
	_, e = dest.CapturePrune(series, 1)
	must(e)
	h, e := dest.CaptureHistory(series)
	must(e)
	before.about(h)
	after, _, e := replicaDisclosureDigest2424(before)
	must(e)
	if after == old || len(before.Proofs) != 1 || before.Proofs[0].Generation != gens[2] {
		t.Fatal("actual prune must alter live-filtered claims", before)
	}
	original, e := readReplicaRecord(record, series)
	must(e)
	still, _, e := replicaDisclosureDigest2424(original)
	must(e)
	if still != old {
		t.Fatal("historical file changed")
	}
	// A full recheck creates new current historical proof and explicitly advances oldest-read time.
	cfg.Verify = "full"
	if e = func() error { _, e := updateReplica(cfg); return e }(); e != nil {
		t.Fatal(e)
	}
	current, e := readReplicaRecord(record, series)
	must(e)
	p := current.newest()
	if p == nil || p.Since != 0 || p.OldestRead.IsZero() || p.At.Before(p.OldestRead) || p.At.After(time.Now().Add(time.Minute)) {
		t.Fatal("full proof", p)
	}
	updated, _, e := replicaDisclosureDigest2424(current)
	must(e)
	if updated == old || updated == after {
		t.Fatal("full current proof identity")
	}
	t.Logf("historical declaration survives original file; filtered proof count=%d live capture count=%d full proof generation=%d", len(before.Proofs), len(h.Generations), p.Generation)
}
