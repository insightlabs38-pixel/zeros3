package main

// Exact owner test helper declarations extracted from zeros3_df93_test.go.
import (
	"fmt"
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

func df93Populate(t *testing.T, s *Store) []string {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("c"))
	shared := genRandomBytes(93001, 300_000)
	block := genRandomBytes(93002, 70_000)
	rep := slices.Concat(block, block, block, block, block) // repeated chunk runs inside one object
	mustPutObject(t, s, "b", "shared1", shared, "", nil)
	mustPutObject(t, s, "c", "shared2", shared, "", nil)
	mustPutObject(t, s, "b", "rep", rep, "", nil)
	mustPutObject(t, s, "b", "empty", nil, "", nil)
	mustPutObject(t, s, "b", "a b/c%d#e?f@x", genRandomBytes(93003, 5000), "", nil)
	for v := range 3 { // history: three overwrites, the last reusing the shared body
		body := genRandomBytes(int64(93010+v), 120_000)
		if v == 2 {
			body = shared
		}
		mustPutObject(t, s, "b", "ver", body, "", nil)
	}
	mustPutObject(t, s, "b", "gone", rep[:150_000], "", nil)
	df89Snap(t, s, "b", "")
	mustOK(t, s.DeleteObject("b", "gone"))
	mustPutObject(t, s, "b", "ver", genRandomBytes(93020, 90_000), "", nil)
	df89Snap(t, s, "b", "")
	df89Snap(t, s, "c", "")
	for i := range 3 {
		mustPutObject(t, s, "b", fmt.Sprintf("small/%d", i), genRandomBytes(int64(93030+i), 2000+i), "", nil)
	}
	id, err := s.CreateMultipartUpload("b", "mp", "", nil)
	mustOK(t, err)
	_, err = s.UploadPart("b", "mp", id, 1, shared[:200_000])
	mustOK(t, err)
	_, err = s.UploadPart("b", "mp", id, 2, rep)
	mustOK(t, err)
	return []string{"b/shared1", "c/shared2", "b/rep", "b/empty", "b/a b/c%d#e?f@x", "b/ver", "b/small/0", "b/small/2"}
}

func TestDF93StatsSnapshotRoots(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			forEachLayout(t, func(t *testing.T) {
				s, err := OpenStore(t.TempDir())
				mustOK(t, err)
				t.Cleanup(func() { s.Close() })
				if paged {
					mustOK(t, s.enableSnapshotPages())
				}
				df93Populate(t, s)
				scan := func(tables bool) reachabilityResult {
					t.Helper()
					rr, err := s.reachabilityScanOpts(reachOpts{dependencies: true, fullSnapshots: !tables})
					mustOK(t, err)
					return rr
				}
				same := func(label string) {
					t.Helper()
					a, b := scan(false), scan(true)
					// manTbl is filled from a map in iteration order: compare it as a set.
					ka, kb := slices.Clone(a.manTbl.keys), slices.Clone(b.manTbl.keys)
					cmp32 := func(x, y [32]byte) int { return slices.Compare(x[:], y[:]) }
					slices.SortFunc(ka, cmp32)
					slices.SortFunc(kb, cmp32)
					if !slices.Equal(ka, kb) {
						t.Fatalf("%s: live manifest sets differ", label)
					}
					a.manTbl, b.manTbl = nil, nil
					// authListed comes from a map too.
					la, lb := slices.Clone(a.authListed), slices.Clone(b.authListed)
					slices.SortFunc(la, cmp32)
					slices.SortFunc(lb, cmp32)
					if !slices.Equal(la, lb) {
						t.Fatalf("%s: record listings differ", label)
					}
					a.authListed, b.authListed = nil, nil
					t.Logf("%s: authority record files %d", label, b.AuthFiles)
					if b.AuthFiles > 0 || b.AuthFaults > 0 { // stats' authority accounting: the scan's listing or a fresh one
						rr := scan(true)
						got, err := s.authorityStorage(rr)
						mustOK(t, err)
						rr = scan(true)
						rr.authListed = nil
						want, err := s.authorityStorage(rr)
						mustOK(t, err)
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("%s: authority storage differs:\n got %+v\nwant %+v", label, got, want)
						}
					}
					if !reflect.DeepEqual(a, b) {
						va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
						for i := range va.NumField() {
							if fa, fb := fmt.Sprintf("%+v", va.Field(i)), fmt.Sprintf("%+v", vb.Field(i)); fa != fb {
								t.Errorf("field %s differs", va.Type().Field(i).Name)
							}
						}
						t.Fatalf("%s: scan with root tables differs from the full scan\nfull %+v\ntables %+v", label, a, b)
					}
				}
				stats := func() string {
					t.Helper()
					var out []byte
					for _, sel := range []statsScope{{}, {bucket: "b"}, {bucket: "b", prefix: "small/"}, {bucket: "b", key: "ver"}, {bucket: "c"}} {
						res, err := s.computeStats(sel)
						mustOK(t, err)
						j, _ := json.Marshal(res)
						out = append(out, j...)
					}
					return string(out)
				}
				first := stats()
				same("tables")
				if again := stats(); again != first {
					t.Fatalf("stats changed between calls:\n%s\n%s", first, again)
				}
				sets, _ := s.scanSnapshotRoots()
				path := s.snapshotPath(sets[0].id)
				orig, err := os.ReadFile(path)
				mustOK(t, err)
				bad := slices.Clone(orig)
				bad[len(bad)/2] ^= 1
				mustOK(t, os.WriteFile(path, bad, 0o600))
				same("damaged")
				if rr := scan(true); rr.OK() {
					t.Fatal("a damaged snapshot must be an issue")
				}
				mustOK(t, os.WriteFile(path, orig, 0o600))
				same("restored")
				if again := stats(); again != first {
					t.Fatalf("stats changed after restoration:\n%s\n%s", first, again)
				}
			})
		})
	}
}
