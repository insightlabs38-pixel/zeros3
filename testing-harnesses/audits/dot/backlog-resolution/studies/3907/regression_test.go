package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeVolumeProofState3907(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for _, a := range []struct {
		name        string
		size, block int64
		fan         int
	}{
		{"ordinary", 64 << 20, 4096, 64}, {"sparse-unaligned", 3<<40 + 123, 64 << 10, 32},
	} {
		t.Run(a.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root, e := s.VolumeCreate(a.size, VolumeGeometry{Block: int(a.block), Fanout: a.fan})
			must(e)
			w, e := s.VolumeOpenWriter(root.Volume, root.Gen)
			must(e)
			_, e = w.WriteAt(source[:2*a.block], 0)
			must(e)
			must(w.WriteZeroes(3*a.block, 2*a.block))
			_, e = w.WriteAt(source[2*a.block:3*a.block], 6*a.block)
			must(e)
			end := a.size/a.block*a.block - a.block
			_, e = w.WriteAt(source[3*a.block:4*a.block], end)
			must(e)
			root, e = w.Commit()
			must(e)
			must(w.Close())
			old := root
			w, e = s.VolumeOpenWriter(root.Volume, root.Gen)
			must(e)
			must(w.Discard(0, a.block))
			must(w.WriteZeroes(6*a.block, a.block))
			_, e = w.WriteAt(source[4*a.block:5*a.block], 3*a.block)
			must(e)
			root, e = w.Commit()
			must(e)
			must(w.Close())
			type frame struct {
				r      *VolumeRoot
				wire   []byte
				q      []VolumeProofRange
				want   []VolumeProofState
				maxOut int64
			}
			var frames []frame
			for _, r := range []*VolumeRoot{old, root} {
				rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
				must(e)
				var ext []VolumeExtent
				must(rd.Extents(func(x VolumeExtent) error { ext = append(ext, x); return nil }))
				q := []VolumeProofRange{{0, 8 * a.block}, {a.block - 512, 6*a.block + 1024}, {2 * a.block, 4096}, {4*a.block + 111, 4096}, {end - 512, a.block + 1024}, {a.size - 100, 300}, {a.size, 123}, {a.size + 1, 99}, {0, 0}}
				f := frame{r: r, q: q}
				var data, zero, hole int64
				for _, z := range q {
					f.maxOut += z.Len
					ln := max(0, min(z.Len, r.Size-z.Off))
					b := make([]byte, ln)
					if ln > 0 {
						n, e := rd.ReadAt(b, z.Off)
						must(e)
						if int64(n) != ln {
							t.Fatal("native read")
						}
					}
					x := VolumeProofState{Data: b}
					var allocated int64
					for _, v := range ext {
						lo, hi := max(v.Off, z.Off), min(v.Off+v.Len, z.Off+ln)
						if hi <= lo {
							continue
						}
						allocated += hi - lo
						if v.Zero {
							zero += hi - lo
						} else {
							data += hi - lo
						}
						if j := len(x.Extents) - 1; j >= 0 && x.Extents[j].Zero == v.Zero && x.Extents[j].Off+x.Extents[j].Len == lo {
							x.Extents[j].Len += hi - lo
						} else {
							x.Extents = append(x.Extents, VolumeProofExtent{lo, hi - lo, v.Zero})
						}
					}
					hole += ln - allocated
					f.want = append(f.want, x)
				}
				must(rd.Close())
				if data == 0 || zero == 0 || hole == 0 {
					t.Fatal("actual allocation state controls", data, zero, hole)
				}
				f.wire, e = s.VolumeRangeProof(r.Volume, r.Gen, q, 32<<20, f.maxOut)
				must(e)
				frames = append(frames, f)
				t.Logf("actual %s gen=%d requested=%d wire=%d dataSpansBytes=%d zeroSpansBytes=%d holeBytes=%d", a.name, r.Gen, f.maxOut, len(f.wire), data, zero, hole)
			}
			z, e := s.Verify(true)
			must(e)
			if !z.OK() {
				t.Fatal(z.Issues)
			}
			must(s.VolumeDelete(root.Volume))
			for _, f := range frames {
				got, e := VerifyVolumeRangeProofState(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire)), f.maxOut)
				must(e)
				if !reflect.DeepEqual(got, f.want) {
					t.Fatal("exact source-retired clipped allocation state")
				}
				raw, e := VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire)), f.maxOut)
				must(e)
				for i, x := range got {
					if !bytes.Equal(x.Data, raw[i]) {
						t.Fatal("original byte verifier compatibility")
					}
				}
				if _, e = VerifyVolumeRangeProofState(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire)), f.maxOut-1); e == nil {
					t.Fatal("recipient budget")
				}
			}
		})
	}
}
