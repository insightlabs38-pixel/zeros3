package main

import (
	"cmp"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func memoSnapCompare1801(s *Store, old, now []snapshotEntryV1, x *CaptureMemberDiff, limit int, need func([]bundleChunkDesc), hits, miss *int, budget int) error {
	h := &packHandles{}
	defer h.close()
	type slot struct {
		id, sha string
		rows    []bundleChunkDesc
		body    string
		charge  int
		ready   bool
	}
	var table [256]slot
	used := 0
	nibble := func(b byte) int {
		if b >= '0' && b <= '9' {
			return int(b - '0')
		}
		if b >= 'a' && b <= 'f' {
			return int(b-'a') + 10
		}
		if b >= 'A' && b <= 'F' {
			return int(b-'A') + 10
		}
		return 0
	}
	chunks := func(e *snapshotEntryV1) ([]bundleChunkDesc, string, error) {
		idx := 0
		if len(e.ManifestSHA256) >= 2 {
			idx = nibble(e.ManifestSHA256[0])*16 + nibble(e.ManifestSHA256[1])
		}
		c := &table[idx]
		same := c.id == e.ManifestUUID && c.sha == e.ManifestSHA256
		if same && c.ready {
			*hits++
			return c.rows, c.body, nil
		}
		if !same {
			used -= c.charge
			*c = slot{id: e.ManifestUUID, sha: e.ManifestSHA256}
		}
		*miss++
		sha, err := decodeHexSHA256(e.ManifestSHA256)
		if err != nil {
			return nil, "", err
		}
		man, err := s.readVerifiedManifestH(e.ManifestUUID, sha, h, true)
		out := make([]bundleChunkDesc, 0, len(man.Chunks))
		for _, c := range man.Chunks {
			sum, derr := decodeHexSHA256(c.SHA256)
			if err = cmp.Or(err, derr); err != nil {
				break
			}
			out = append(out, bundleChunkDesc{sum, uint32(c.Length)})
		}
		if err == nil && same {
			cost := 64 + len(man.ObjectSHA256) + cap(out)*40
			if used+cost <= budget {
				c.rows = out
				c.body = man.ObjectSHA256
				c.charge = cost
				c.ready = true
				used += cost
			}
		}
		return out, man.ObjectSHA256, err
	}
	have := map[[32]byte]bool{}
	var fresh []bundleChunkDesc
	for i, j := 0, 0; i < len(old) || j < len(now); {
		order := 0
		if i == len(old) {
			order = 1
		} else if j == len(now) {
			order = -1
		} else {
			order = strings.Compare(old[i].Key, now[j].Key)
		}
		if order == 0 && old[i].ManifestUUID == now[j].ManifestUUID && old[i].ManifestSHA256 == now[j].ManifestSHA256 {
			i, j = i+1, j+1
			continue
		}
		var c CaptureChange
		var was, is string
		if order <= 0 {
			l, sum, err := chunks(&old[i])
			if err != nil {
				return fmt.Errorf("%s: %w", old[i].Key, err)
			}
			for _, x := range l {
				have[x.sha] = true
			}
			c, was = CaptureChange{Path: old[i].Key, Change: "removed", OldSize: old[i].Size}, sum
			i++
		}
		if order >= 0 {
			l, sum, err := chunks(&now[j])
			if err != nil {
				return fmt.Errorf("%s: %w", now[j].Key, err)
			}
			fresh, is = append(fresh, l...), sum
			if c.Path, c.Size = now[j].Key, now[j].Size; order > 0 {
				c.Change = "added"
			} else if c.Change = "content"; was == is {
				c.Change = "attributes"
			}
			j++
		}
		if c.Change != "attributes" {
			x.Differ += max(c.Size, c.OldSize)
		}
		x.note(c, limit)
	}
	need(slices.DeleteFunc(fresh, func(c bundleChunkDesc) bool { return have[c.sha] }))
	return nil
}

func TestBacklogNativeAliasDiffMemo1801(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{1024, 4096} {
		for _, alias := range []bool{true, false} {
			t.Run(fmt.Sprintf("%d/%t", n, alias), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				ok(e)
				defer s.Close()
				s.writeSnapCatalogs = true
				ok(s.CreateBucket("fixture"))
				ok(s.CreateBucket("basis"))
				for i := range 16 {
					_, e = s.PutObject("basis", fmt.Sprintf("src/%02d", i), src[i*65536:(i+1)*65536], "", nil)
					ok(e)
				}
				fill := func(phase int) {
					if alias {
						var do []TransactionChange
						for i := range n {
							do = append(do, TransactionChange{Copy: fmt.Sprintf("s3://basis/src/%02d", i%8+phase*8), To: fmt.Sprintf("s3://fixture/key/%06d", i)})
						}
						_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: do})
						ok(e)
					} else {
						for i := range n {
							off := (i%8 + phase*8) * 65536
							_, e = s.PutObject("fixture", fmt.Sprintf("key/%06d", i), src[off:off+65536], "", nil)
							ok(e)
						}
					}
				}
				fill(0)
				series := newUUIDv7()
				a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "aliases", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
				ok(e)
				fill(1)
				b, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
				ok(e)
				da, e := s.readSnapshot(a.Members[0].ID)
				ok(e)
				db, e := s.readSnapshot(b.Members[0].ID)
				ok(e)
				if len(da.Entries) != n || len(db.Entries) != n {
					t.Fatal("geometry")
				}
				var expected CaptureMemberDiff
				var want map[[32]byte]uint32
				for trial := range 3 {
					for _, memo := range []bool{trial%2 == 0, trial%2 != 0} {
						runtime.GC()
						var aa, bb runtime.MemStats
						runtime.ReadMemStats(&aa)
						ts := time.Now()
						var got CaptureMemberDiff
						needs := map[[32]byte]uint32{}
						need := func(l []bundleChunkDesc) {
							for _, x := range l {
								needs[x.sha] = x.length
							}
						}
						hits, miss := 0, 0
						if memo {
							e = memoSnapCompare1801(s, da.Entries, db.Entries, &got, 17, need, &hits, &miss, 4<<20)
						} else {
							e = s.snapCompare(da.Entries, db.Entries, &got, 17, need)
						}
						ok(e)
						elapsed := time.Since(ts)
						runtime.ReadMemStats(&bb)
						if want == nil {
							want, expected = needs, got
						} else if !reflect.DeepEqual(want, needs) || !reflect.DeepEqual(expected, got) {
							t.Fatal("diff mismatch", n, alias, expected, got)
						}
						t.Logf("aliasDiff1801 n=%d aliases=%t memo=%t trial=%d ns=%d alloc=%d hits=%d miss=%d needs=%d", n, alias, memo, trial, elapsed.Nanoseconds(), bb.TotalAlloc-aa.TotalAlloc, hits, miss, len(needs))
					}
				}
				var tiny CaptureMemberDiff
				tinyNeed := map[[32]byte]uint32{}
				hits, miss := 0, 0
				ok(memoSnapCompare1801(s, da.Entries, db.Entries, &tiny, 17, func(l []bundleChunkDesc) {
					for _, x := range l {
						tinyNeed[x.sha] = x.length
					}
				}, &hits, &miss, 0))
				if hits != 0 || !reflect.DeepEqual(tiny, expected) || !reflect.DeepEqual(tinyNeed, want) {
					t.Fatal("tiny budget", hits, miss)
				}
				actual, e := s.CaptureDiff(series, a.Generation, fmt.Sprint(b.Generation), 17)
				ok(e)
				if len(actual.Members) != 1 || actual.Members[0].Changed != expected.Changed || actual.Members[0].Differ != expected.Differ || actual.Needs != len(want) || !reflect.DeepEqual(actual.Members[0].Changes, expected.Changes) {
					t.Fatal(actual, expected)
				}
				vr, e := s.Verify(true)
				ok(e)
				if !vr.OK() {
					t.Fatal(vr.Issues)
				}
			})
		}
	}
}
