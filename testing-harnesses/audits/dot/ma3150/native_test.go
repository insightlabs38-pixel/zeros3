package main

import (
	"encoding/hex"
	"errors"
	"math/rand/v2"
	"os"
	"reflect"
	"sort"
	"testing"
)

func ma3150Less(a, b packScrubIssue) bool {
	if a.Pack != b.Pack {
		return a.Pack < b.Pack
	}
	if a.Offset != b.Offset {
		return a.Offset < b.Offset
	}
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	x, y := -1, -1
	if a.Record != nil {
		x = *a.Record
	}
	if b.Record != nil {
		y = *b.Record
	}
	if x != y {
		return x < y
	}
	return a.Detail < b.Detail
}

func ma3150Sort(v []packScrubIssue) {
	sort.Slice(v, func(i, j int) bool { return ma3150Less(v[i], v[j]) })
}

func TestMA3150ShuffledDiagnosticPrefix(t *testing.T) {
	type event struct {
		id, kind string
		ord      int
		e        packEntry
		err      error
	}
	rng := rand.New(rand.NewPCG(0x3150, 2))
	const cases = 32
	for k := 0; k < cases; k++ {
		n := 760
		switch k % 8 {
		case 0:
			n = 0
		case 1:
			n = 1
		case 2:
			n = 255
		case 3:
			n = 256
		case 4:
			n = 257
		}
		var rows []event
		var want []packScrubIssue
		for j := 0; j < n; j++ {
			x := event{[]string{"cold/d", "warm/a", "hot/g"}[rng.IntN(3)], []string{"record-header", "record-payload", "pack-body"}[rng.IntN(3)], rng.IntN(160), packEntry{logical: 1}, errors.New([]string{"example-a", "example-b"}[rng.IntN(2)])}
			x.e.sha[0] = byte(x.ord)
			if x.kind == "pack-body" {
				x.ord = -1
			} else {
				x.e.off = uint64(x.ord + 1)
			}
			issue := packScrubIssue{Pack: x.id, Kind: x.kind, Detail: x.err.Error()}
			if x.ord >= 0 {
				pos := x.ord
				issue.Record = &pos
				issue.SHA256 = hex.EncodeToString(x.e.sha[:])
				issue.Length = x.e.logical
				issue.Offset = x.e.off
			}
			want = append(want, issue)
			rows = append(rows, x)
		}
		rng.Shuffle(n, func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
		var got packScrubReport
		for _, x := range rows {
			recordPackScrubIssue(&got, x.id, x.kind, x.ord, x.e, x.err)
		}
		ma3150Sort(want)
		ma3150Sort(got.Issues)
		if got.IssueCount != n || !reflect.DeepEqual(got.Issues, want[:min(n, 256)]) {
			t.Fatalf("case %d differs; total=%d retained=%d", k, got.IssueCount, len(got.Issues))
		}
	}
	t.Logf("MA3150 canonical diagnostic oracle cases=%d", cases)
}

func TestMA3150NativeScrubDiagnosticPrefix(t *testing.T) {
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	f := s.formatSnapshot().StoreFormatVersion
	for p := 0; p < 5; p++ {
		bodies := make([][]byte, 77+p*11)
		for i := range bodies {
			bodies[i] = b4Body(20000+1000*p+i, 256+31*i+319*p)
		}
		pack, rows := fb07AddRawPack(t, s, bodies...)
		if p == 4 {
			continue
		}
		file, err := os.OpenFile(pack.path, os.O_RDWR, 0)
		mustOK(t, err)
		for i, e := range rows {
			at := int64(e.off) + int64(i)%int64(e.stored)
			var old [1]byte
			_, err = file.ReadAt(old[:], at)
			mustOK(t, err)
			old[0] ^= 1
			_, err = file.WriteAt(old[:], at)
			mustOK(t, err)
		}
		mustOK(t, file.Sync())
		mustOK(t, file.Close())
	}
	files, err := listPackInventory(dir, f)
	mustOK(t, err)
	var want []packScrubIssue
	var size, records int64
	for _, p := range files {
		st, err := os.Stat(p.path)
		mustOK(t, err)
		size += st.Size()
		info, _, _ := verifyPackFileReport(p.path, nil, func(kind string, ordinal int, e packEntry, err error) {
			x := packScrubIssue{Pack: p.scrubID(), Kind: kind, Detail: err.Error()}
			if ordinal >= 0 {
				x.Record = &ordinal
				x.SHA256 = hex.EncodeToString(e.sha[:])
				x.Length = e.logical
				x.Offset = e.off
			}
			want = append(want, x)
		})
		records += int64(info.records)
	}
	ma3150Sort(want)
	if len(want) <= 256 {
		t.Fatalf("bad fixture: reports=%d", len(want))
	}
	stockMismatch := 0
	for _, w := range []int{1, 2, 4, 8} {
		stock, err := ma3150StockScrub(dir, f, 0, w, "")
		mustOK(t, err)
		if stock.Packs != len(files) || stock.IssueCount != len(want) || stock.AssignedBytes != size || len(stock.Issues) != 256 {
			t.Fatalf("stock coverage changed: %+v", stock)
		}
		if !reflect.DeepEqual(want[:256], stock.Issues) {
			stockMismatch++
		}
		for cycle := 0; cycle < 4; cycle++ {
			r, err := scrubSealedPacks(dir, f, 0, w, "")
			mustOK(t, err)
			if r.IssueCount != len(want) || !reflect.DeepEqual(want[:256], r.Issues) || r.AssignedBytes != size || r.Packs != len(files) || int64(r.IndexedRecords) != records {
				t.Fatalf("workers=%d cycle=%d report not the exact canonical prefix: counts=%d/%d packs=%d", w, cycle, r.IssueCount, len(r.Issues), r.Packs)
			}
			if _, err = s.repairScrubReport(t.Context(), r, nil); err == nil {
				t.Fatal("an incomplete report became repairable")
			}
		}
	}
	first, err := os.Stat(files[0].path)
	mustOK(t, err)
	a, err := scrubSealedPacks(dir, f, first.Size(), 4, "")
	mustOK(t, err)
	b, err := scrubSealedPacks(dir, f, 0, 4, a.Last)
	mustOK(t, err)
	if a.Packs != 1 || a.Packs+b.Packs != len(files) || a.Next == "" || a.AssignedBytes+b.AssignedBytes != size || a.IssueCount+b.IssueCount != len(want) {
		t.Fatal("resume changed coverage")
	}
	t.Logf("MA3150 canonical native prefix passes=16 counted=%d retained=256 assigned=%d indexed=%d stock_prefix_mismatches=%d/4", len(want), size, records, stockMismatch)
}
