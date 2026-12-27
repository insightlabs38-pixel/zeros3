package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeSnapshotCoverage2441(t *testing.T) {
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
	dir := t.TempDir()
	root := filepath.Join(dir, "source")
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	must(s.CreateBucket("snapshots"))
	for i := range 64 {
		at := i * 4096
		_, e = s.PutObject("snapshots", fmt.Sprintf("source/%02d", i), raw[at:at+4096], "application/octet-stream", nil)
		must(e)
	}
	type record struct {
		id, kind      string
		raw, portable [32]byte
		old           bool
	}
	var records []record
	create := func(kind string, old bool) {
		id := newUUIDv7()
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "snapshots"}
		var e error
		d.Entries, e = s.captureSnapshotEntries("snapshots", "")
		must(e)
		legacy, e := encodeSnapshotDescriptor(d)
		must(e)
		var data []byte
		switch kind {
		case "legacy":
			data = legacy
		case "paged":
			must(s.enableSnapshotPages())
			data, e = s.buildSnapshotPages(d, legacy)
			must(e)
			if !bytes.HasPrefix(data, []byte(snapshotPagesMagic)) {
				t.Fatal("actual paged producer")
			}
		case "catalog":
			s.writeSnapshotPages = false
			data, _, e = s.snapshotForm(d, legacy)
			must(e)
			if !isSnapCatalog(data) {
				t.Fatal("actual typed catalog producer")
			}
		}
		must(s.publishSnapshotData(id, data))
		h, e := s.snapshotCommitment(id)
		must(e)
		if h != sha256.Sum256(legacy) {
			t.Fatal("portable identity", kind)
		}
		disk, e := os.ReadFile(s.snapshotPath(id))
		must(e)
		if !bytes.Equal(disk, data) {
			t.Fatal("actual stored root")
		}
		records = append(records, record{id, kind, sha256.Sum256(disk), h, old})
	}
	for _, k := range []string{"legacy", "paged", "catalog"} {
		create(k, true)
	}
	must(s.Close())
	var domains []string
	for i := range 3 {
		p := filepath.Join(dir, fmt.Sprint("domain", i))
		must(os.Mkdir(p, 0700))
		domains = append(domains, p)
	}
	must(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	must(e)
	sync := func() {
		mark := func() (*liveSet, error) {
			rr, e := s.reachabilityScan(false, nil)
			if e != nil {
				return nil, e
			}
			if !rr.OK() {
				return nil, fmt.Errorf("closure")
			}
			return rr.liveSet(), nil
		}
		p, e := s.protectSync(context.Background(), 0, mark, nil)
		must(e)
		if p.Meta == nil || !p.Meta.Published || p.Uncovered != 0 {
			t.Fatal("actual protected snapshot generation", p)
		}
	}
	sync()
	_, seq := s.journalEnd()
	for _, k := range []string{"legacy", "paged", "catalog"} {
		create(k, false)
	}
	_, after := s.journalEnd()
	if seq != after {
		t.Fatal("snapshot sequence unexpectedly separate contract", seq, after)
	}
	check := func(stage string, ds []string, fresh bool) {
		plan, e := s.recoveryState(true)
		must(e)
		stock, e := s.recoveryState()
		must(e)
		must(stock.stockRecoveryDomains2441(ds))
		stock.finish()
		must(e)
		must(plan.recoveryDomains(ds))
		plan.finish()
		sealed, e := plan.seal()
		must(e)
		if bytes.Contains(sealed, []byte("snapshotStorage")) || bytes.Contains(sealed, []byte("snapshot_storage")) {
			t.Fatal("transient field leaked into wire")
		}
		planFile := filepath.Join(dir, "plan-"+stage+".json")
		must(os.WriteFile(planFile, sealed, 0600))
		decoded, e := readRecoveryPlan(planFile)
		must(e)
		if decoded.Sum != plan.Sum {
			t.Fatal("unchanged plan format")
		}
		for _, r := range decoded.Roots {
			if r.snapshotStorage != ([32]byte{}) {
				t.Fatal("unverified persisted storage proof")
			}
		}
		p, set, e := protRestorePlaces(ds, "")
		must(e)
		src, e := openMendSource(p)
		must(e)
		if src.g.JournalSeq != plan.JournalSeq {
			t.Fatal("actual same frontier")
		}
		var covered, exact, stockCovered int
		for _, r := range stock.Roots {
			if r.Kind == "snapshot" && len(r.Covered) > 0 {
				stockCovered++
			}
		}
		by := map[string]int{}
		for _, r := range records {
			for _, pr := range plan.Roots {
				if pr.Kind == "snapshot" && pr.ID == r.id {
					if pr.snapshotStorage != r.raw || pr.Commitment != fmt.Sprintf("%x", r.portable) {
						t.Fatal("exact dual commitments")
					}
					if len(pr.Covered) > 0 {
						covered++
					}
				}
			}
			entry := src.at("snapshots/" + r.id + ".snap")
			if entry == nil {
				if r.old || fresh {
					t.Fatal("expected actual captured snapshot", r.kind)
				}
				continue
			}
			b, e := src.bytes(entry)
			must(e)
			if sha256.Sum256(b) != r.raw || !r.old && !fresh {
				t.Fatal("exact captured storage root", r.kind)
			}
			exact++
			by[r.kind]++
		}
		src.r.close()
		p.close()
		dst := filepath.Join(dir, "restored-"+stage)
		_, result, e := protectRestore(context.Background(), ds, set, dst)
		must(e)
		if !result.OK() {
			t.Fatal(result.Issues)
		}
		rs, e := OpenStore(dst)
		must(e)
		defer rs.Close()
		actual := 0
		for _, r := range records {
			h, e := rs.snapshotCommitment(r.id)
			if r.old || fresh {
				must(e)
				if h != r.portable {
					t.Fatal("restored canonical snapshot", r.kind)
				}
				actual++
			} else if e == nil {
				t.Fatal("new snapshot absent in actual older generation")
			}
		}
		if actual != exact || covered != exact || stockCovered != 6 || exact != map[bool]int{false: 3, true: 6}[fresh] {
			t.Fatal("root coverage reference", stage, actual, exact, covered)
		}
		t.Logf("stage=%s domains=%d sequence=%d stock_covered=%d native_covered=%d exact_storage_roots=%d independently_restored_portable=%d forms=%v", stage, len(ds), seq, stockCovered, covered, exact, actual, by)
	}
	check("older", domains, false)
	check("older-one-lost", domains[:2], false)
	sync()
	check("fresh", domains, true)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
