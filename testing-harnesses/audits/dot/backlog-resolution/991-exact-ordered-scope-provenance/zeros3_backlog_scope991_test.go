package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type scopeRow991 struct {
	bucket, key, uuid string
	hash              [32]byte
}
type scopeKey991 struct {
	bucket, key string
	posts       []uint32
}
type scopeIndex991 struct {
	rows                  []scopeRow991
	keys                  []scopeKey991
	verified              map[string][32]byte
	occurrences, postings int
}

func (p *scopeIndex991) bytes() int64 {
	n := int64(cap(p.rows))*80 + int64(cap(p.keys))*56
	for _, r := range p.rows {
		n += int64(len(r.bucket) + len(r.key) + len(r.uuid))
	}
	for _, k := range p.keys {
		n += 4 * int64(cap(k.posts))
	}
	return n // conservative simple structural charge; excludes map overhead
}
func buildScope991(s *Store) (*scopeIndex991, error) {
	p := &scopeIndex991{verified: map[string][32]byte{}}
	// Full native verified manifest enumeration is retained; this is not a substitute.
	if e := s.eachLiveManifest(nil, func(lm liveMan) error { p.verified[lm.man.ManifestUUID] = lm.hash; return nil }); e != nil {
		return nil, e
	}
	type keyPair struct{ b, k string }
	byKey := map[keyPair][]uint32{}
	type distinct struct {
		b, k, u string
		h       [32]byte
	}
	seen := map[distinct]bool{}
	add := func(b, k, u string, h [32]byte) error {
		p.occurrences++
		if got, ok := p.verified[u]; !ok || got != h {
			return fmt.Errorf("root proof inconsistent")
		}
		d := distinct{b, k, u, h}
		if seen[d] {
			return nil
		}
		seen[d] = true
		k2 := keyPair{b, k}
		byKey[k2] = append(byKey[k2], uint32(len(p.rows)))
		p.rows = append(p.rows, scopeRow991{b, k, u, h})
		p.postings++
		return nil
	}
	if e := s.nsEachRoot(nil, func(_ bool, k, u []byte, h [32]byte) error {
		b, ks, _ := bytes.Cut(k, []byte{0})
		return add(string(b), string(ks), string(u), h)
	}); e != nil {
		return nil, e
	}
	snaps, issues := s.scanSnapshots()
	if len(issues) != 0 {
		return nil, fmt.Errorf("snapshot issue: %v", issues)
	}
	for _, sn := range snaps {
		for _, e := range sn.Entries {
			h, err := decodeHexSHA256(e.ManifestSHA256)
			if err != nil {
				return nil, err
			}
			if err = add(sn.SourceBucket, e.Key, e.ManifestUUID, h); err != nil {
				return nil, err
			}
		}
	}
	for k, v := range byKey {
		p.keys = append(p.keys, scopeKey991{k.b, k.k, v})
	}
	sort.Slice(p.keys, func(i, j int) bool {
		a, b := p.keys[i], p.keys[j]
		if a.bucket != b.bucket {
			return a.bucket < b.bucket
		}
		return a.key < b.key
	})
	return p, nil
}
func (p *scopeIndex991) query(bucket, prefix string) []scopeRow991 {
	start := sort.Search(len(p.keys), func(i int) bool { k := p.keys[i]; return k.bucket > bucket || k.bucket == bucket && k.key >= prefix })
	var ord []uint32
	for _, k := range p.keys[start:] {
		if k.bucket != bucket || !strings.HasPrefix(k.key, prefix) {
			break
		}
		ord = append(ord, k.posts...)
	}
	slices.Sort(ord)
	seen := map[string]bool{}
	var out []scopeRow991
	for _, n := range ord {
		r := p.rows[n]
		if !seen[r.uuid] {
			seen[r.uuid] = true
			out = append(out, r)
		}
	}
	return out
}
func TestBacklogScope991(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_991_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 256
	key := func(i int) string { return fmt.Sprintf("family/%02d/object/%04d", i/64, i) }
	body := func(i, ep int) []byte {
		id := (i + 13*ep) % 128
		off := id * 16381
		out := make([]byte, 0, 160<<10)
		start := (id % 4) * 131071
		out = append(out, raw[start:start+(128<<10)]...)
		return append(out, raw[off:off+(32<<10)]...)
	}
	put := func(i, ep int) {
		b := body(i, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	snap := func() string {
		entries, e := s.captureSnapshotEntries("b", "")
		if e != nil {
			t.Fatal(e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		return d.SnapshotID
	}
	var snapA, snapB string
	for epoch := 0; epoch < 8; epoch++ {
		switch epoch {
		case 0:
			for i := range keys {
				put(i, 0)
			}
		case 1:
			snapA = snap()
		case 2:
			for i := 0; i < keys; i += 8 {
				put(i, 1)
			}
		case 3:
			snapB = snap()
		case 4:
			for i := 0; i < keys; i += 16 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		case 5:
			if e = s.deleteSnapshot(snapA); e != nil {
				t.Fatal(e)
			}
		case 6:
			if e = s.deleteSnapshot(snapB); e != nil {
				t.Fatal(e)
			}
		case 7:
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		buildStart := time.Now()
		p, e := buildScope991(s)
		if e != nil {
			t.Fatal(e)
		}
		buildWall := time.Since(buildStart)
		var nativeTime, queryTime time.Duration
		var queries, yielded int
		for _, prefix := range []string{"", "family/", "family/00/", "family/01/", "family/02/", "family/03/", "family/03/object/020", "family/04/", "missing/"} {
			want := func(bucket, key string) bool { return bucket == "b" && strings.HasPrefix(key, prefix) }
			at := time.Now()
			var native []scopeRow991
			e = s.eachLiveManifest(want, func(lm liveMan) error {
				native = append(native, scopeRow991{lm.bucket, lm.key, lm.man.ManifestUUID, lm.hash})
				return nil
			})
			nativeTime += time.Since(at)
			if e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			got := p.query("b", prefix)
			queryTime += time.Since(at)
			if !slices.Equal(got, native) {
				t.Fatalf("epoch %d prefix %q differs: %d vs %d", epoch, prefix, len(got), len(native))
			}
			queries++
			yielded += len(got)
		}
		t.Logf("scope991 epoch=%d occurrences=%d unique_key_postings=%d verified=%d queries=%d yielded=%d build=%s native=%s query=%s logical_index_bytes=%d", epoch, p.occurrences, p.postings, len(p.verified), queries, yielded, buildWall, nativeTime, queryTime, p.bytes())
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("epoch deep", epoch, e, vr.Issues)
		}
		for i := 0; i < keys; i += 31 {
			if epoch >= 4 && i%16 == 0 {
				continue
			}
			version := 0
			if epoch >= 2 && i%8 == 0 {
				version = 1
			}
			ent, m, e := s.headServed("b", key(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, version)) {
				t.Fatal("source body", epoch, i, e)
			}
		}
	}
}
