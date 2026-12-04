//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const ma8StoreID = "018f6849-5b29-7000-8000-000000000001"

func ma8FrameInputs(n int) []journalFrameIn {
	rows := make([]journalFrameIn, n)
	for i := range rows {
		rows[i] = journalFrameIn{recType: recordTypeCreateBucket, payload: fmt.Appendf(nil, `{"bucket":"ma8-audit-%06d"}`, i)}
	}
	return rows
}

func TestMA8FrameByteReceipt(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "j.log")
			if grouped {
				if err := os.WriteFile(p, journalGroupFileHeader(ma8StoreID), 0600); err != nil {
					t.Fatal(err)
				}
			}
			rows := ma8FrameInputs(40)
			j, a, e := openJournalOpts(p, journalOpenOpts{grouped: grouped, storeID: ma8StoreID})
			if a != nil || e != nil {
				t.Fatalf("open: %v %v", a, e)
			}
			first := uint64(1)
			var want [][]byte
			for i := 0; i < 80; i++ {
				r := rows[i%23 : 24+i%13]
				s, e := j.appendFrames(r)
				if e != nil || s != first {
					t.Fatalf("append at %d: %v %d", first, e, s)
				}
				first += uint64(len(r))
				for _, v := range r {
					want = append(want, v.payload)
				}
			}
			if e := j.close(); e != nil {
				t.Fatal(e)
			}
			all, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			sum := sha256.Sum256(all)
			t.Logf("exact journal bytes=%d sha256=%s", len(all), hex.EncodeToString(sum[:]))
			next := 0
			j, a, e = openJournalOpts(p, journalOpenOpts{grouped: grouped, storeID: ma8StoreID, readOnly: true, apply: func(r journalRecord) error {
				if next >= len(want) || r.seq != uint64(next+1) || !bytes.Equal(r.payload, want[next]) {
					return fmt.Errorf("unexpected replay at %d", next)
				}
				next++
				return nil
			}})
			if a != nil || e != nil || next != len(want) {
				t.Fatalf("replay: %v %v %d/%d", a, e, next, len(want))
			}
			j.close()
		})
	}
}

func BenchmarkMA8Frame(b *testing.B) {
	for _, n := range []int{4, 32, 128} {
		for _, grouped := range []bool{false, true} {
			b.Run(fmt.Sprintf("rows-%d/grouped-%t", n, grouped), func(b *testing.B) {
				p := filepath.Join(b.TempDir(), "j.log")
				if grouped {
					if err := os.WriteFile(p, journalGroupFileHeader(ma8StoreID), 0600); err != nil {
						b.Fatal(err)
					}
				}
				j, a, e := openJournalOpts(p, journalOpenOpts{grouped: grouped, storeID: ma8StoreID})
				if a != nil || e != nil {
					b.Fatalf("open: %v %v", a, e)
				}
				defer j.close()
				rows := ma8FrameInputs(n)
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if _, e := j.appendFrames(rows); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
