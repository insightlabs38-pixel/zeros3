package main

import (
	"fmt"
	"iter"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func streamSnapCompare1786(s *Store, a, b *snapCatalog, x *CaptureMemberDiff, limit int, need func([]bundleChunkDesc)) error {
	var ea, eb error
	seq := func(c *snapCatalog, e *error) iter.Seq2[string, snapRow] {
		return func(yield func(string, snapRow) bool) {
			*e = s.snapRows(c, func(k string, r *snapRow) error {
				if !yield(k, *r) {
					return fmt.Errorf("stopped")
				}
				return nil
			})
		}
	}
	an, as := iter.Pull2(seq(a, &ea))
	defer as()
	bn, bs := iter.Pull2(seq(b, &eb))
	defer bs()
	ak, ar, ao := an()
	bk, br, bo := bn()
	h := &packHandles{}
	defer h.close()
	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		man, e := s.readVerifiedManifestH(string(nsAppendUUID(nil, r.man[:])), r.sha, h, true)
		if e != nil {
			return nil, "", e
		}
		out := make([]bundleChunkDesc, 0, len(man.Chunks))
		for _, c := range man.Chunks {
			sum, e := decodeHexSHA256(c.SHA256)
			if e != nil {
				return nil, "", e
			}
			out = append(out, bundleChunkDesc{sum, uint32(c.Length)})
		}
		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}
	var fresh []bundleChunkDesc
	for ao || bo {
		order := 0
		if !ao {
			order = 1
		} else if !bo {
			order = -1
		} else {
			order = strings.Compare(ak, bk)
		}
		if order == 0 && ar.man == br.man && ar.sha == br.sha {
			ak, ar, ao = an()
			bk, br, bo = bn()
			continue
		}
		var c CaptureChange
		var was, is string
		if order <= 0 {
			l, sum, e := chunks(ar)
			if e != nil {
				return fmt.Errorf("%s: %w", ak, e)
			}
			for _, v := range l {
				have[v.sha] = true
			}
			c, was = CaptureChange{Path: ak, Change: "removed", OldSize: ar.size}, sum
			ak, ar, ao = an()
		}
		if order >= 0 {
			l, sum, e := chunks(br)
			if e != nil {
				return fmt.Errorf("%s: %w", bk, e)
			}
			fresh, is = append(fresh, l...), sum
			c.Path, c.Size = bk, br.size
			if order > 0 {
				c.Change = "added"
			} else if was == is {
				c.Change = "attributes"
			} else {
				c.Change = "content"
			}
			bk, br, bo = bn()
		}
		if c.Change != "attributes" {
			x.Differ += max(c.Size, c.OldSize)
		}
		x.note(c, limit)
	}
	if ea != nil {
		return ea
	}
	if eb != nil {
		return eb
	}
	need(slices.DeleteFunc(fresh, func(c bundleChunkDesc) bool { return have[c.sha] }))
	return nil
}
func TestBacklogNativeStreamSnapDiff1786(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, n := range []int{4096, 16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			ok(e)
			defer s.Close()
			s.writeSnapCatalogs = true
			ok(s.CreateBucket("fixture"))
			for i := range n {
				off := (i % 256) * 4096
				_, e = s.PutObject("fixture", fmt.Sprintf("key/%06d", i), src[off:off+4096], "text/plain", nil)
				ok(e)
			}
			series := newUUIDv7()
			a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "diff", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "objects", Kind: "snapshot", Bucket: "fixture"}}}, func() {})
			ok(e)
			ca, e := s.snapCatalogAt(a.Members[0].ID)
			ok(e)
			if ca == nil {
				t.Fatal("not catalog")
			}
			for _, edits := range []int{0, 16, 512} {
				for i := range edits {
					key := fmt.Sprintf("key/%06d", i*3)
					off := (i % 256) * 4096
					switch i % 4 {
					case 0:
						_, e = s.PutObject("fixture", key, src[off:off+4096], "text/plain", map[string]string{"meta": "new"})
					case 1:
						_, e = s.PutObject("fixture", key, src[(off+4096):(off+8192)], "", nil)
					case 2:
						_, e = s.PutObject("fixture", fmt.Sprintf("new/%06d", i), src[off:off+4096], "", nil)
					case 3:
						e = s.DeleteObject("fixture", key)
					}
					ok(e)
				}
				b, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
				ok(e)
				cb, e := s.snapCatalogAt(b.Members[0].ID)
				ok(e)
				if cb == nil {
					t.Fatal("not catalog")
				}
				for _, limit := range []int{0, 17, 10000} {
					var want CaptureMemberDiff
					var wn map[[32]byte]uint32
					for trial := range 2 {
						for _, stream := range []bool{trial%2 == 0, trial%2 != 0} {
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
							if stream {
								e = streamSnapCompare1786(s, ca, cb, &got, limit, need)
							} else {
								var da, db snapshotDescriptorV1
								da, e = s.snapDescriptor(ca)
								ok(e)
								db, e = s.snapDescriptor(cb)
								ok(e)
								e = s.snapCompare(da.Entries, db.Entries, &got, limit, need)
							}
							ok(e)
							elapsed := time.Since(ts)
							runtime.ReadMemStats(&bb)
							if wn == nil {
								want, wn = got, needs
							} else if !reflect.DeepEqual(want, got) || !reflect.DeepEqual(wn, needs) {
								t.Fatal("compare", n, edits, limit, want, got, len(wn), len(needs))
							}
							t.Logf("snapStream1786 n=%d edits=%d limit=%d trial=%d stream=%t ns=%d alloc=%d needs=%d changed=%d", n, edits, limit, trial, stream, elapsed.Nanoseconds(), bb.TotalAlloc-aa.TotalAlloc, len(needs), got.Changed+got.Added+got.Removed)
						}
					}
					full, e := s.CaptureDiff(series, a.Generation, fmt.Sprint(b.Generation), limit)
					ok(e)
					if len(full.Members) != 1 || full.Members[0].Differ != want.Differ || full.Members[0].Added != want.Added || full.Members[0].Removed != want.Removed || full.Members[0].Changed != want.Changed || full.Needs != len(wn) || !reflect.DeepEqual(full.Members[0].Changes, want.Changes) {
						t.Fatal("native full diff differs", full, want)
					}
				}
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
