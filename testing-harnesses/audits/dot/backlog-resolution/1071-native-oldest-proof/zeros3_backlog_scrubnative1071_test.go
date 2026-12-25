package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ageEntry1071 struct {
	id   string
	file packInventoryFile
	size int64
	last int
}

func TestBacklogScrubNative1071(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1071_ROOT")
	src, e := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	save := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = save }()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	seen := map[[32]byte]bool{}
	want := map[string][]byte{}
	var keys []string
	off := 0
	put := func(n int) {
		for count := 0; count < n; {
			size := 2048 + (len(keys)%5)*1024
			if off+size > len(src) {
				t.Fatal("source bound")
			}
			b := src[off : off+size]
			off += size
			id := sha256.Sum256(b)
			if seen[id] {
				continue
			}
			seen[id] = true
			key := fmt.Sprintf("k/%04d", len(keys))
			if _, e = s.PutObject("b", key, b, "", nil); e != nil {
				t.Fatal(e)
			}
			keys = append(keys, key)
			want[key] = b
			count++
		}
	}
	compact := func() {
		s.Close()
		s = nil
		co := defaultCompactOptions()
		co.TargetBytes, co.MinBytes, co.Compress = 1024, 1, false
		if _, e = compactStore(dir, co); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
	}
	put(48)
	compact()
	receipt := filepath.Join(t.TempDir(), "scrub-age.json")
	last := map[string]int{}
	complete := map[string]int{}
	for epoch := 1; epoch <= 12; epoch++ {
		if epoch == 6 {
			for _, k := range keys[:12] {
				if e = s.DeleteObject("b", k); e != nil {
					t.Fatal(e)
				}
				delete(want, k)
			}
			s.Close()
			s = nil
			if _, e = gcCollect(dir, true); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			put(16)
			compact()
		}
		f, e := loadOrInitFormat(dir, filepath.Join(dir, "FORMAT.json"))
		if e != nil {
			t.Fatal(e)
		}
		inv, e := listPackInventory(dir, f.StoreFormatVersion)
		if e != nil || len(inv) == 0 {
			t.Fatalf("inventory %d %v", len(inv), e)
		}
		if epoch == 1 && len(inv) < 40 {
			t.Fatalf("need many native sealed packs %d", len(inv))
		}
		active := map[string]bool{}
		var items []ageEntry1071
		var total, maxSize int64
		for _, p := range inv {
			st, e := os.Stat(p.path)
			if e != nil {
				t.Fatal(e)
			}
			id := p.scrubID()
			active[id] = true
			total += st.Size()
			maxSize = max(maxSize, st.Size())
			items = append(items, ageEntry1071{id, p, st.Size(), last[id]})
		}
		for id := range last {
			if !active[id] {
				delete(last, id)
				delete(complete, id)
			}
		}
		slices.SortFunc(items, func(a, b ageEntry1071) int {
			if a.last < b.last {
				return -1
			}
			if a.last > b.last {
				return 1
			}
			if a.id < b.id {
				return -1
			}
			if a.id > b.id {
				return 1
			}
			return 0
		})
		budget := max(maxSize, total/3)
		spent := int64(0)
		checked := 0
		records := 0
		for _, r := range items {
			if r.size > budget-spent {
				break
			}
			issues := 0
			info, _, e := verifyPackFileReport(r.file.path, nil, func(_ string, _ int, _ packEntry, _ error) { issues++ })
			if e != nil || issues != 0 || info.id+packFileSuffix != r.file.name || info.records < 1 {
				t.Fatalf("ordinary complete native pack proof %s %d %v", r.id, issues, e)
			}
			last[r.id] = epoch
			complete[r.id] = info.records
			checked++
			records += info.records
			spent += r.size
		}
		if spent > budget || checked == 0 {
			t.Fatal("budget or progress")
		}
		unknown := 0
		maxAge := 0
		for id := range active {
			l := last[id]
			if l == 0 {
				unknown++
			} else {
				maxAge = max(maxAge, epoch-l)
			}
		}
		data, e := json.Marshal(last)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(data)
		if e = os.WriteFile(receipt, data, 0600); e != nil {
			t.Fatal(e)
		}
		raw, e := os.ReadFile(receipt)
		if e != nil || sha256.Sum256(raw) != h {
			t.Fatal("receipt", e)
		}
		last = map[string]int{}
		if e = json.Unmarshal(raw, &last); e != nil {
			t.Fatal(e)
		}
		t.Logf("scrubnative1071 epoch=%d inventory=%d total=%d budget=%d spent=%d packs=%d records=%d unverified=%d max_age=%d", epoch, len(inv), total, budget, spent, checked, records, unknown, maxAge)
		if epoch == 5 || epoch == 12 {
			if unknown != 0 {
				t.Fatal("full live coverage not achieved", unknown)
			}
			stock, e := scrubSealedPacks(dir, f.StoreFormatVersion, 0, 1, "")
			if e != nil || stock.IssueCount != 0 || stock.AssignedBytes != total || stock.Packs != len(inv) {
				t.Fatal("native baseline", stock, e)
			}
			proofRecords := 0
			for id := range active {
				proofRecords += complete[id]
			}
			if proofRecords != stock.IndexedRecords {
				t.Fatal("coverage proof counts", proofRecords, stock.IndexedRecords)
			}
		}
	}
	for k, b := range want {
		_, g, e := s.GetObject("b", k)
		if e != nil || !bytes.Equal(g, b) {
			t.Fatal("native current root", k, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("native deep %+v %v", v, e)
	}
}
