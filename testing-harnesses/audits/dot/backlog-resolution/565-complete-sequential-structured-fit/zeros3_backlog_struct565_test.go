package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var backlogStruct565 bool
var calls565, positive565 atomic.Int64

func cpu565() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type struct565Pos struct{ idx, slot, kind int }

// Complete sequential native reads, retaining only precisely the original sample
// coordinates. No early return on a partial read or skipped part of a tensor.
func streamStruct565(e *ncNumcore_encoder, t *ncNumcoreTensor, pl *ncNumcore_tplan, rows, cols, n int) (bool, bool, error) {
	calls565.Add(1)
	dt, size, _, ok := pl.src.Info(int(pl.ref.TIdx))
	if !ok || !dt.IsFloat() || pl.ref.Perm.Kind != 0 || int64(n)*int64(dt.Width()) > size {
		return false, false, ncNumcoreErrFormat7
	}
	tw, bw := t.DT.Width(), dt.Width()
	var ps []struct565Pos
	rank, scale := rows >= 48 && cols >= 48, n >= 512
	if rank {
		for i := 0; i < 48; i++ {
			for j := 0; j < 48; j++ {
				ps = append(ps, struct565Pos{i*(rows-1)/47*cols + j*(cols-1)/47, i*48 + j, 0})
			}
		}
	}
	if scale {
		for i := 0; i < 512; i++ {
			ps = append(ps, struct565Pos{i * (n - 1) / 511, i, 1})
		}
	}
	slices.SortFunc(ps, func(a, b struct565Pos) int { return cmp.Compare(a.idx, b.idx) })
	ts := [][]byte{make([]byte, 48*48*tw), make([]byte, 512*tw)}
	bs := [][]byte{make([]byte, 48*48*bw), make([]byte, 512*bw)}
	chunk := max(1, (64<<10)/max(tw, bw))
	tb, bb := make([]byte, chunk*tw), make([]byte, chunk*bw)
	k := 0
	for lo := 0; lo < n; lo += chunk {
		count := min(chunk, n-lo)
		target, base := tb[:count*tw], bb[:count*bw]
		if err := ncNumcore_readFull(e.tgt, target, t.Off+int64(lo*tw)); err != nil {
			return false, false, err
		}
		if err := pl.src.ReadTensor(e.ctx, int(pl.ref.TIdx), int64(lo*bw), base); err != nil {
			return false, false, err
		}
		for k < len(ps) && ps[k].idx < lo+count {
			x := ps[k]
			i := x.idx - lo
			copy(ts[x.kind][x.slot*tw:], target[i*tw:(i+1)*tw])
			copy(bs[x.kind][x.slot*bw:], base[i*bw:(i+1)*bw])
			k++
		}
	}
	if k != len(ps) {
		return false, false, fmt.Errorf("sample coverage")
	}
	low := rank && ncNumcore_probeLowRank(t.DT, ncNumcoreBase{DT: dt, Data: bs[0]}, ts[0], 48, 48)
	aff := scale && ncNumcore_probeScale(t.DT, ncNumcoreBase{DT: dt, Data: bs[1]}, ts[1], 512)
	if low || aff {
		positive565.Add(1)
	}
	return low, aff, nil
}

type struct565Resolver struct {
	id  ncNumcoreID
	raw *authObjAt
	lay *ncNumcoreLayout
}

func (r struct565Resolver) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	if id != r.id {
		return ncNumcoreStored{}, ncNumcoreErrMissing7
	}
	return ncNumcoreStored{Raw: r.raw, Lay: r.lay}, nil
}
func (r struct565Resolver) Aux(ctx context.Context, id ncNumcoreID) ([]byte, error) {
	return nil, ncNumcoreErrMissing7
}
func TestBacklogStruct565(t *testing.T) {
	defer func() { backlogStruct565 = false }()
	root := os.Getenv("ZEROS3_BACKLOG_556_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	type obj struct {
		raw []byte
		lay *ncNumcoreLayout
		man manifestV1
		sha [32]byte
	}
	var fs []obj
	for _, name := range []string{"base-subset.safetensors", "instruct-subset.safetensors", "different-layout.safetensors"} {
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		lay, e := authZN7Layout(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			t.Fatal(e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", name, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		ent, e := s.lookupObject("b", name)
		if e != nil {
			t.Fatal(e)
		}
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		fs = append(fs, obj{b, lay, m, sha256.Sum256(b)})
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, archiveMinBenefit, 0); e != nil {
		t.Fatal(e)
	}
	for j := 1; j < len(fs); j++ {
		t.Run(fmt.Sprint(j), func(t *testing.T) {
			b, x := fs[0], fs[j]
			by := map[string]int{}
			for i, t := range b.lay.T {
				by[t.Name] = i
			}
			cands := func(i int) []ncNumcoreCand {
				t := x.lay.T[i]
				k, ok := by[t.Name]
				if !ok {
					return nil
				}
				v := b.lay.T[k]
				if t.DT != v.DT || t.Len != v.Len || t.Cols != v.Cols {
					return nil
				}
				return []ncNumcoreCand{{Slot: 0, TIdx: k}}
			}
			var golden [32]byte
			for _, arm := range []struct {
				name               string
				structured, stream bool
			}{{"default", false, false}, {"structured-stock", true, false}, {"structured-stream", true, true}} {
				backlogStruct565 = arm.stream
				calls565.Store(0)
				positive565.Store(0)
				tr, br := s.newAuthObjAt(x.man), s.newAuthObjAt(b.man)
				in := []ncNumcoreBaseIn{{ID: ncNumcoreID(b.sha), Len: int64(len(b.raw)), Src: ncNumcoreRawSource{R: br, L: b.lay}}}
				runtime.GC()
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				at, cpu := time.Now(), cpu565()
				var out bytes.Buffer
				st, e := ncNumcoreEncode(t.Context(), &out, tr, x.lay, in, cands, nil, ncNumcoreEncOpts{Workers: 1, Structured: arm.structured})
				wall, spent := time.Since(at), cpu565()-cpu
				runtime.ReadMemStats(&after)
				tr.close()
				br.close()
				if e != nil {
					t.Fatal(e)
				}
				sum := sha256.Sum256(out.Bytes())
				if arm.name == "structured-stock" {
					golden = sum
				}
				if arm.stream && sum != golden {
					t.Fatal("structured reference exact serialized native bytes")
				}
				o, e := ncNumcoreOpenObject(bytes.NewReader(out.Bytes()), int64(out.Len()))
				if e != nil {
					t.Fatal(e)
				}
				base := s.newAuthObjAt(b.man)
				rv := struct565Resolver{ncNumcoreID(b.sha), base, b.lay}
				h := sha256.New()
				_, e = o.DecodeTo(t.Context(), h, rv, ncNumcoreDecOpts{Workers: 1})
				if e != nil || !bytes.Equal(h.Sum(nil), x.sha[:]) {
					t.Fatal("complete native decoded SHA", e)
				}
				for i := 0; i < 16; i++ {
					off := int64(i*131071+97) % (int64(len(x.raw)) - 4096)
					got, _, e := o.ReadRange(t.Context(), off, 4096, rv, ncNumcoreDecOpts{Workers: 1})
					if e != nil || !bytes.Equal(got, x.raw[off:off+4096]) {
						t.Fatal("exact selected native range", e)
					}
				}
				base.close()
				t.Logf("actual_pair=%d arm=%s serialized=%d sha=%x structured=%d full_evals=%d allocation=%d encode_cpu=%s encode_wall=%s stream_witness_calls=%d stream_positive=%d", j, arm.name, out.Len(), sum, st.Structured, st.FullEvals, after.TotalAlloc-before.TotalAlloc, spent, wall, calls565.Load(), positive565.Load())
			}
		})
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("ordinary native source deep", e, v.Issues)
	}
}
