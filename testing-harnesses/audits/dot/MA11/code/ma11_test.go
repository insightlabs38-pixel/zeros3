//go:build linux

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func ma11HashFile(t testing.TB, n int) (*os.File, []byte) {
	t.Helper()
	f, e := os.Create(filepath.Join(t.TempDir(), "prefix"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { f.Close() })
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i + 3*(i>>12))
	}
	if _, e = f.Write(data); e != nil {
		t.Fatal(e)
	}
	return f, data
}

func ma11HashRef(data []byte) [][32]byte {
	o := make([][32]byte, 0, (int64(len(data))+nsHashBlock-1)/nsHashBlock)
	for i := int64(0); i < int64(len(data)); i += nsHashBlock {
		o = append(o, sha256.Sum256(data[i:min(int64(len(data)), i+nsHashBlock)]))
	}
	return o
}

func TestMA11CheckpointPrefixes(t *testing.T) {
	f, data := ma11HashFile(t, 3*(1<<20)+137)
	orig := nsHashBlock
	nsHashBlock = 1 << 20
	defer func() { nsHashBlock = orig }()
	for _, n := range []int{0, 41, 1 << 20, len(data)} {
		want := ma11HashRef(data[:n])
		for _, reuse := range []int{0, n / int(nsHashBlock)} {
			to := int64(reuse) * nsHashBlock
			got, e := journalBlockHashes(f, int64(n), want[:reuse], to)
			if e != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("shape %d reuse %d: %v", n, reuse, e)
			}
		}
	}
}

func BenchmarkMA11Hash(b *testing.B) {
	f, data := ma11HashFile(b, 6*(1<<20)+8192)
	orig := nsHashBlock
	nsHashBlock = 1 << 20
	defer func() { nsHashBlock = orig }()
	for _, c := range []struct {
		name     string
		n, reuse int
	}{{"empty", 0, 0}, {"small-tail", 8192, 0}, {"reuse-only", 6 << 20, 6}, {"reuse-and-tail", len(data), 6}, {"full", len(data), 0}} {
		b.Run(c.name, func(b *testing.B) {
			want := ma11HashRef(data[:c.n])
			b.SetBytes(int64(c.n) - int64(c.reuse)*nsHashBlock)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				got, e := journalBlockHashes(f, int64(c.n), want[:c.reuse], int64(c.reuse)*nsHashBlock)
				if e != nil || !reflect.DeepEqual(got, want) {
					b.Fatal(e)
				}
			}
		})
	}
}

func ma11Archived(t testing.TB, i int, offset bool) []byte {
	t.Helper()
	at := time.Unix(1721111100+int64(i), int64(i%1000)).UTC()
	if offset {
		at = at.In(time.FixedZone("local-test", 19800))
	}
	v := journalArchivedVersionPayload{VersionID: "018f6849-5b29-7000-8000-000000000001", ManifestUUID: "018f6849-5b29-7000-8000-000000000002", ManifestSHA256: strings.Repeat("ab", 32), Size: int64(i), ETag: strings.Repeat("ff", 16), ContentType: "application/json", ArchivedAt: at, Reason: historyReasonOverwritten}
	p := journalPutPayloadV2{Bucket: "audit", Key: strings.Repeat("archives/path/", 24) + fmt.Sprintf("%06d", i), ManifestUUID: v.ManifestUUID, ManifestSHA256: v.ManifestSHA256, Size: int64(i + 1), ETag: v.ETag, ContentType: v.ContentType, VersionID: v.VersionID, Previous: &v}
	raw, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	return raw
}

func TestMA11ArchivedTimeParity(t *testing.T) {
	in := &strIntern{m: map[string]string{}}
	for i := range 800 {
		b := ma11Archived(t, i, i%2 != 0)
		var want, got journalPutPayloadV2
		if e := json.Unmarshal(b, &want); e != nil {
			t.Fatal(e)
		}
		if !decodePutV2Fast(b, &got, in) || !reflect.DeepEqual(want, got) {
			t.Fatalf("canonical archived-time parity at %d", i)
		}
	}
}

func BenchmarkMA11Archived(b *testing.B) {
	for _, offset := range []bool{false, true} {
		b.Run(fmt.Sprint(offset), func(b *testing.B) {
			in := &strIntern{m: map[string]string{}}
			raw := ma11Archived(b, 231, offset)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				var got journalPutPayloadV2
				if !decodePutV2Fast(raw, &got, in) || got.Previous == nil {
					b.Fatal("decode")
				}
			}
		})
	}
}

func ma11Prune(t testing.TB, n int) (*Store, []*historyVersionEntry) {
	t.Helper()
	s := &Store{}
	s.ns.init()
	s.ns.startBulk()
	old := make([]*historyVersionEntry, n)
	for i := range old {
		old[i] = &historyVersionEntry{versionID: fmt.Sprintf("old-%06d", i), size: int64(i), seq: uint64(i + 1)}
	}
	s.ns.histMut.set(nsKey("b", "k"), old)
	return s, old
}
func ma11Entry(ids ...string) journalPruneHistoryEntry {
	return journalPruneHistoryEntry{Bucket: "b", Key: "k", VersionIDs: ids}
}

func TestMA11PruneModel(t *testing.T) {
	s, old := ma11Prune(t, 500)
	p := journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{ma11Entry("missing"), ma11Entry(old[17].versionID, old[0].versionID), ma11Entry(old[17].versionID, old[499].versionID)}}
	apply, n, e := s.planHistoryRemoval(p)
	if e != nil || n != 3 {
		t.Fatalf("plan %d %v", n, e)
	}
	before, _ := s.histFindCK(nsKey("b", "k"))
	if !reflect.DeepEqual(before, old) {
		t.Fatal("changed before apply")
	}
	apply()
	kept, e := s.histFindCK(nsKey("b", "k"))
	if e != nil || len(kept) != 497 {
		t.Fatal(e, len(kept))
	}
	j := 0
	for i, v := range old {
		if i == 0 || i == 17 || i == 499 {
			continue
		}
		if v != kept[j] {
			t.Fatal("prune order changed")
		}
		j++
	}
	if old[17].seq != 18 {
		t.Fatal("snapshot changed")
	}
	q := journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{ma11Entry("missing")}}
	u, n, e := s.planHistoryRemoval(q)
	if e != nil || n != 0 {
		t.Fatal(e, n)
	}
	u()
}
func BenchmarkMA11Prune(b *testing.B) {
	for _, n := range []int{64, 4096} {
		s, old := ma11Prune(b, n)
		for _, no := range []bool{false, true} {
			id := old[n/2].versionID
			if no {
				id = "absent"
			}
			p := journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{ma11Entry(id)}}
			b.Run(fmt.Sprintf("%d/no-match-%t", n, no), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					_, num, e := s.planHistoryRemoval(p)
					if e != nil || (num == 0) != no {
						b.Fatal(e, num)
					}
				}
			})
		}
	}
}

func ma11Store(t testing.TB, n int, seen bool) (*Store, []*rootCommitReq, func()) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.ns.auto = false
	s.ns.startBulk()
	rows := make([]*rootCommitReq, n)
	old := &objectEntry{size: 1, seq: 1, manifestUUID: "018f6849-5b29-7000-8000-000000000002", etag: "old", contentType: "text/plain"}
	for i := range rows {
		rows[i] = &rootCommitReq{bucket: "b", key: strings.Repeat("archives/path/", 32) + fmt.Sprintf("%06d", i), manUUID: old.manifestUUID, man: manifestV1{TotalLength: 2, ETag: "new", ContentType: "text/plain"}}
	}
	reset := func() {
		s.ns.objMut.m = make(map[string]*objectEntry, n)
		s.ns.objMut.n = 0
		s.ns.histMut.m = make(map[string][]*historyVersionEntry, n)
		s.ns.histMut.n = 0
		s.buckets["b"].count = 0
		for _, r := range rows {
			r.entry = nil
			r.err = nil
			if seen {
				s.objSet("b", r.key, old, false)
			}
		}
	}
	reset()
	return s, rows, reset
}

func TestMA11NativeRootBatch(t *testing.T) {
	s, rows, _ := ma11Store(t, 4, true)
	before := s.journal.nextSeq
	for i, r := range rows {
		if i != 1 {
			continue
		}
		r.key = rows[0].key
		r.check = func(cur *objectEntry, exists bool) error {
			if !exists || cur.size != 2 {
				return fmt.Errorf("overlay predecessor not visible")
			}
			return nil
		}
	}
	s.runRootCommits(rows)
	for i, r := range rows {
		if r.err != nil || r.entry == nil || r.entry.seq != before+uint64(i) {
			t.Fatalf("root %d %v", i, r.err)
		}
		h, e := s.histFindCK(nsKey("b", r.key))
		if e != nil || len(h) < 1 || h[0].size != 1 {
			t.Fatalf("history %d: %v %v", i, h, e)
		}
	}
	seen, e := s.histFindCK(nsKey("b", rows[0].key))
	if e != nil || len(seen) != 2 || seen[0].seq != before || seen[1].seq != before+1 {
		t.Fatal("ordered duplicate history", e)
	}
}

func BenchmarkMA11Commit(b *testing.B) {
	for _, n := range []int{1, 16} {
		for _, seen := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/overwrite-%t", n, seen), func(b *testing.B) {
				s, rows, reset := ma11Store(b, n, seen)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					s.runRootCommits(rows)
					for _, r := range rows {
						if r.err != nil || r.entry == nil {
							b.Fatal(r.err)
						}
					}
					b.StopTimer()
					reset()
					b.StartTimer()
				}
			})
		}
	}
}
