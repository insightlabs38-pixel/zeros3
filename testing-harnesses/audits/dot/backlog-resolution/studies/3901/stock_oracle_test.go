package main

import (
	"bytes"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestBacklogNativeExplicitVolumeProof3894(t *testing.T) {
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
	for _, arm := range []struct {
		name        string
		size, block int64
		fan         int
		stride      int64
		count       int
	}{
		{"source-64MiB", 64 << 20, 4096, 64, 384 << 10, 128},
		{"source-3TiB", 3 << 40, 4096, 32, 24 << 30, 96},
		{"source-64KiB-block", 24 << 20, 64 << 10, 32, 256 << 10, 64},
	} {
		t.Run(arm.name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			root, e := s.VolumeCreate(arm.size, VolumeGeometry{Block: int(arm.block), Fanout: arm.fan})
			must(e)
			w, e := s.VolumeOpenWriter(root.Volume, root.Gen)
			must(e)
			for i := 0; i < arm.count; i++ {
				n := int(max(arm.block, 64<<10))
				at := i * n % (len(source) - n)
				got, e := w.WriteAt(source[at:at+n], int64(i)*arm.stride)
				must(e)
				if got != n {
					t.Fatal("actual source write")
				}
			}
			root, e = w.Commit()
			must(e)
			must(w.Close())
			old := root
			for g := 0; g < 4; g++ {
				w, e = s.VolumeOpenWriter(root.Volume, root.Gen)
				must(e)
				at := int64(g) * arm.stride
				_, e = w.WriteAt(source[g*int(arm.block):(g+1)*int(arm.block)], at)
				must(e)
				must(w.WriteZeroes(at+2*arm.block, arm.block))
				must(w.Discard(at+3*arm.block, arm.block))
				root, e = w.Commit()
				must(e)
				must(w.Close())
			}
			type frame struct {
				r      *VolumeRoot
				q      []VolumeProofRange
				wire   []byte
				want   [][]byte
				maxOut int64
			}
			var frames []frame
			for _, r := range []*VolumeRoot{old, root} {
				rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
				must(e)
				first := make([]byte, 4096)
				_, e = rd.ReadAt(first, 0)
				must(e)
				if !bytes.Equal(first, source[:4096]) {
					t.Fatal("independent actual source start")
				}
				if r.Gen == root.Gen {
					for _, at := range []int64{2 * arm.block, 3 * arm.block} {
						v := make([]byte, 4096)
						_, e = rd.ReadAt(v, at)
						must(e)
						if !bytes.Equal(v, make([]byte, 4096)) {
							t.Fatal("independent zero/discard")
						}
					}
				}

				for _, mode := range []string{"clustered", "fragmented", "holes", "wide", "EOF"} {
					f := frame{r: r}
					if mode == "EOF" {
						f.q = []VolumeProofRange{{arm.size - 512, 1024}, {arm.size, 128}, {arm.size + 4096, 64}, {0, 0}}
					} else {
						for i := 0; i < 24; i++ {
							off := int64(i)*arm.stride + 512
							n := int64(4096)
							switch mode {
							case "clustered":
								off = int64(i) * 1024
							case "holes":
								off = int64(i)*arm.stride + arm.stride/2
							case "wide":
								n = 128 << 10
							}
							f.q = append(f.q, VolumeProofRange{off, n})
							if i == 23 {
								f.q = append(f.q, VolumeProofRange{2 * arm.block, 4096}, VolumeProofRange{3 * arm.block, 4096}, VolumeProofRange{arm.block - 512, 1024})
							}
						}
					}
					for _, q := range f.q {
						f.maxOut += q.Len
						b := make([]byte, max(0, min(q.Len, r.Size-q.Off)))
						if len(b) > 0 {
							n, e := rd.ReadAt(b, q.Off)
							if e != nil && e != io.EOF {
								must(e)
							}
							if n != len(b) {
								t.Fatal("native stock clipped")
							}
						}
						f.want = append(f.want, b)
					}
					f.wire, e = s.VolumeRangeProof(r.Volume, r.Gen, f.q, 64<<20, f.maxOut)
					must(e)
					again, e := s.VolumeRangeProof(r.Volume, r.Gen, f.q, int64(len(f.wire)), f.maxOut)
					must(e)
					if !bytes.Equal(again, f.wire) {
						t.Fatal("canonical exact wire")
					}
					if _, e = s.VolumeRangeProof(r.Volume, r.Gen, f.q, int64(len(f.wire))-1, f.maxOut); e == nil {
						t.Fatal("producer wire budget")
					}
					if _, e = s.VolumeRangeProof(r.Volume, r.Gen, f.q, int64(len(f.wire)), f.maxOut-1); e == nil {
						t.Fatal("producer output budget")
					}
					frames = append(frames, f)
					t.Logf("%s gen=%d runs=%d mode=%s requested=%d wire=%d", arm.name, r.Gen, len(r.runs), mode, f.maxOut, len(f.wire))
				}
				must(rd.Close())
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			// Exact caller scope and commitment are retained outside the envelopes.
			must(s.VolumeDelete(root.Volume))
			for _, f := range frames {
				out, e := VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire)), f.maxOut)
				must(e)
				if !reflect.DeepEqual(out, f.want) {
					t.Fatal("source retired exact range output")
				}
				if _, e = VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire))-1, f.maxOut); e == nil {
					t.Fatal("recipient wire budget")
				}
				if _, e = VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, f.wire, int64(len(f.wire)), f.maxOut-1); e == nil {
					t.Fatal("recipient output budget")
				}
				changed := append([]VolumeProofRange(nil), f.q...)
				changed[0].Off++
				if _, e = VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), changed, f.wire, int64(len(f.wire)), f.maxOut); e == nil {
					t.Fatal("changed range")
				}
				bad := bytes.Clone(f.wire)
				bad[len(bad)-1] ^= 1
				if _, e = VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, f.r.Commitment(), f.q, bad, int64(len(bad)), f.maxOut); e == nil {
					t.Fatal("changed proof")
				}
				wrong := f.r.Commitment()
				wrong[0] ^= 1
				if _, e = VerifyVolumeRangeProof(f.r.Volume, f.r.Gen, wrong, f.q, f.wire, int64(len(f.wire)), f.maxOut); e == nil {
					t.Fatal("wrong root")
				}
			}
			t.Logf("%s exact native offline envelopes=%d, source retired", arm.name, len(frames))
		})
	}
}
