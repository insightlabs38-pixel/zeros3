package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMA765GroupedValidation(t *testing.T) {
	p := os.Getenv("MA765_NAMES")
	if p == "" {
		t.Skip("set MA765_NAMES")
	}
	body, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(names) != 2880 {
		t.Fatal("name fixture")
	}
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i := range 4096 {
		key := fmt.Sprintf("j/%05d/%s", i, names[i%len(names)])
		if i%2 == 0 {
			key += strings.Repeat("/x-shared-metadata", 24)
		}
		_, e = s.PutObject("b", key, p1cBody(i, 153), "application/x-test", nil)
		mustOK(t, e)
	}
	path := filepath.Join(root, "journal", "visibility.log")
	mustOK(t, s.Close())
	f, e := os.Open(path)
	mustOK(t, e)
	fi, e := f.Stat()
	mustOK(t, e)
	var records []journalFrameIn
	scan, _, callbackErr, err := scanJournalGroups(f, 0, fi.Size(), 0, true, func(r journalRecord) error {
		records = append(records, journalFrameIn{recType: r.recType, payload: r.payload})
		return nil
	})
	mustOK(t, callbackErr)
	mustOK(t, err)
	mustOK(t, f.Close())
	if len(records) != 4097 || scan.Damage != nil {
		t.Fatal("invalid authenticated native stream")
	}
	for _, shape := range []struct {
		name  string
		width int
		group bool
	}{{"native", 0, true}, {"batch32", 32, true}, {"over_buffer", 4096, true}, {"flat", 32, false}} {
		t.Run(shape.name, func(t *testing.T) {
			use := path
			if shape.width != 0 {
				d := t.TempDir()
				mustOK(t, os.MkdirAll(filepath.Join(d, "journal"), 0755))
				mustOK(t, os.MkdirAll(filepath.Join(d, "tmp"), 0700))
				id := "0190a000-0000-7000-8000-000000000765"
				use = filepath.Join(d, "journal", "visibility.log")
				if shape.group {
					id, e = initializeGroupedJournal(d, id)
					mustOK(t, e)
				}
				j, _, e := openJournalOpts(use, journalOpenOpts{storeID: id, grouped: shape.group})
				mustOK(t, e)
				for batch := range slices.Chunk(records, shape.width) {
					_, e = j.appendFrames(batch)
					mustOK(t, e)
				}
				mustOK(t, j.close())
			}
			f, e := os.Open(use)
			mustOK(t, e)
			defer f.Close()
			z, e := f.Stat()
			mustOK(t, e)
			n := z.Size()
			scan := func(end int64, keep bool, apply func(journalRecord) error) (journalScan, journalGroupPos) {
				if shape.group {
					a, b, c, d := scanJournalGroups(f, 0, end, 0, keep, apply)
					mustOK(t, c)
					mustOK(t, d)
					return a, b
				}
				a, c, d := scanJournalRange(f, 0, end, 0, keep, apply)
				mustOK(t, c)
				mustOK(t, d)
				return a, journalGroupPos{}
			}
			ma765Borrow = false
			ma765Count = false
			want, pos := scan(n, false, nil)
			if want.ValidEnd != n || want.Frames != len(records) || want.Damage != nil {
				t.Fatal("full scan fixture")
			}
			part, pp := scan(n-1, false, nil)
			for _, alt := range []bool{false, true} {
				ma765Borrow = alt
				ma765Count = true
				ma765Total, ma765Resident = 0, 0
				got, gp := scan(n, false, nil)
				if !reflect.DeepEqual(got, want) || gp != pos {
					t.Fatal("scan proof changed")
				}
				t.Logf("MA765 geometry=%s fast=%t stream_B=%d group_B=%d resident_B=%d", shape.name, alt, n, ma765Total, ma765Resident)
				if shape.name == "over_buffer" && alt && ma765Total-ma765Resident <= journalReadBuffer {
					t.Fatal("missing >buffer group")
				}
				q, qp := scan(n-1, false, nil)
				if !reflect.DeepEqual(q, part) || qp != pp {
					t.Fatal("incomplete group classification")
				}
				ma765Resident = 0
				i := 0
				dig := sha256.New()
				got, _ = scan(n, true, func(r journalRecord) error {
					if i == len(records) || records[i].recType != r.recType || !slices.Equal(records[i].payload, r.payload) {
						t.Fatal("callback bytes differ")
					}
					i++
					dig.Write(r.payload)
					return nil
				})
				if i != len(records) || !reflect.DeepEqual(got, want) || ma765Resident != 0 || len(dig.Sum(nil)) != 32 {
					t.Fatal("callback fallback")
				}
			}
			ma765Count = false
			for round := range 9 {
				for slot := range 3 {
					ma765Borrow = (round+slot)%2 != 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0, c0 := time.Now(), df61CPU()
					for range 24 {
						g, gp := scan(n, false, nil)
						if g.ValidEnd != n || g.Frames != want.Frames || gp != pos {
							t.Fatal("timed proof differs")
						}
					}
					wall, cpu := time.Since(t0), df61CPU()-c0
					runtime.ReadMemStats(&b)
					t.Logf("MA765 shape=%s round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=%d", shape.name, round, slot, ma765Borrow, cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		})
	}
}
