package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type ma78Read struct {
	p        []byte
	calls, n atomic.Int64
	delay    time.Duration
}

func (r *ma78Read) ReadAt(b []byte, off int64) (int, error) {
	r.calls.Add(1)
	r.n.Add(int64(len(b)))
	if r.delay > 0 {
		time.Sleep(r.delay)
	}
	return bytes.NewReader(r.p).ReadAt(b, off)
}
func (r *ma78Read) reset() { r.calls.Store(0); r.n.Store(0) }

type ma78Resolve struct {
	id, auxID ncNumcoreID
	object    ncNumcoreStored
	aux       []byte
	reads     atomic.Int64
	auxReads  atomic.Int64
	wait      time.Duration
}

func (r *ma78Resolve) Open(ctx context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	r.reads.Add(1)
	if r.wait > 0 {
		time.Sleep(r.wait)
	}
	if e := ctx.Err(); e != nil {
		return ncNumcoreStored{}, e
	}
	if r.id != id {
		return ncNumcoreStored{}, ncNumcoreErrMissing7
	}
	return r.object, nil
}
func (r *ma78Resolve) Aux(ctx context.Context, id ncNumcoreID) ([]byte, error) {
	r.auxReads.Add(1)
	if r.wait > 0 {
		time.Sleep(r.wait)
	}
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if r.auxID != id {
		return nil, ncNumcoreErrMissing7
	}
	return r.aux, nil
}

func ma78Actual(t testing.TB) (base, target []byte, rows, cols int64, name string) {
	t.Helper()
	home := os.Getenv("MA78_CORPUS")
	for i, label := range []string{"rc", "rb"} {
		j, e := os.ReadFile(filepath.Join(home, label+".json"))
		if e != nil {
			t.Fatal(e)
		}
		var spec struct {
			Stage  string
			Slices []struct {
				Role, Cohort, Dtype, Name, File, Sha256 string
				N, Rows, Cols                           int64
			}
		}
		if e = json.Unmarshal(j, &spec); e != nil {
			t.Fatal(e)
		}
		found := false
		for _, m := range spec.Slices {
			if m.Role != "attention0" || m.Cohort != "holdout" {
				continue
			}
			if m.Dtype != "BF16" || m.Rows*m.Cols*2 != m.N {
				t.Fatal("bad geometry", m)
			}
			v, e := os.ReadFile(filepath.Join(home, m.File))
			x := sha256.Sum256(v)
			if e != nil || int64(len(v)) != m.N || hex.EncodeToString(x[:]) != m.Sha256 {
				t.Fatal("slice identity", label, e)
			}
			if i == 0 {
				base, name, rows, cols = v, m.Name, m.Rows, m.Cols
			} else if m.Name != name || m.Rows != rows || m.Cols != cols {
				t.Fatal("mismatched pairs")
			} else {
				target = v
			}
			found = true
		}
		if !found {
			t.Fatal("fixture missing", label)
		}
	}
	return
}

type ma78Pair struct {
	raw       []byte
	target    *ncNumcoreObject
	layout    *ncNumcoreLayout
	baseBytes []byte
	baseID    ncNumcoreID
}

func ma78New(t testing.TB, tw, bw int64) ma78Pair {
	t.Helper()
	raw, tgt, _, cols, name := ma78Actual(t)
	l := &ncNumcoreLayout{Size: int64(len(raw)), T: []ncNumcoreTensor{{DT: ncNumcoreDBF16, Off: 0, Len: int64(len(raw)), Cols: cols, Name: name}}}
	ctx := context.Background()
	var a, b bytes.Buffer
	id := ncNumcoreID(sha256.Sum256(raw))
	s := ncNumcoreRawSource{R: bytes.NewReader(raw), L: l}
	_, e := ncNumcoreEncode(ctx, &a, bytes.NewReader(raw), l, nil, nil, nil, ncNumcoreEncOpts{Window: bw, Workers: 1, CompactBases: true})
	if e != nil {
		t.Fatal(e)
	}
	_, e = ncNumcoreEncode(ctx, &b, bytes.NewReader(tgt), l, []ncNumcoreBaseIn{{ID: id, Len: int64(len(raw)), Src: s}}, func(int) []ncNumcoreCand { return []ncNumcoreCand{{Slot: 0}} }, nil,
		ncNumcoreEncOpts{Window: tw, Workers: 1, CompactBases: true})
	if e != nil {
		t.Fatal(e)
	}
	o, e := ncNumcoreOpenObject(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if e != nil || len(o.Bases) != 1 || o.T[0].Ref == nil {
		t.Fatalf("a dependency is needed for the fixture %v", e)
	}
	return ma78Pair{tgt, o, l, a.Bytes(), id}
}
func (p ma78Pair) init(t testing.TB, delay time.Duration) (*ma78Resolve, *ma78Read) {
	t.Helper()
	ioR := &ma78Read{p: p.baseBytes}
	b, e := ncNumcoreOpenObject(ioR, int64(len(p.baseBytes)))
	if e != nil || b.FileSHA != p.baseID {
		t.Fatal(e)
	}
	ioR.reset()
	ioR.delay = delay
	r := &ma78Resolve{id: p.baseID, object: ncNumcoreStored{Obj: b}, wait: delay}
	return r, ioR
}
func TestMA78AuthenticOverlap(t *testing.T) {
	ctx := context.Background()
	for _, sc := range []struct {
		tw, bw  int64
		Workers int
	}{{4096, 65536, 1}, {4096, 65536, 4}, {4096, 65536, 8}, {32768, 32768, 4}, {8192, 32768, 4}} {
		p := ma78New(t, sc.tw, sc.bw)
		r, c := p.init(t, 250*time.Microsecond)
		var out bytes.Buffer
		st, e := p.target.DecodeTo(ctx, &out, r, ncNumcoreDecOpts{Workers: sc.Workers, CacheBytes: 8 << 20})
		if e != nil || !bytes.Equal(out.Bytes(), p.raw) {
			t.Fatal("decode differs", e)
		}
		fmt.Printf("ma78-exact overlap tw=%d bw=%d workers=%d sha=%x\n", sc.tw, sc.bw, sc.Workers, sha256.Sum256(out.Bytes()))
		fmt.Printf("ma78-overlap tw=%d bw=%d workers=%d opens=%d baseReads=%d baseBytes=%d allWindows=%d payload=%d\n",
			sc.tw, sc.bw, sc.Workers, r.reads.Load(), c.calls.Load(), c.n.Load(), st.Windows, st.PayloadBytes)
	}
}

func ma78Mat() ([]byte, ncNumcoreID) {
	h := binary.LittleEndian.AppendUint32(nil, 1)
	h = binary.LittleEndian.AppendUint32(h, 5)
	h = append(h, "probe"...)
	h = binary.LittleEndian.AppendUint32(h, 1)
	h = binary.LittleEndian.AppendUint32(h, 64)
	for i := 0; i < 64; i++ {
		h = binary.LittleEndian.AppendUint32(h, 0x3f800000)
	}
	return h, ncNumcoreID(sha256.Sum256(h))
}
func TestMA78ConcurrentLookups(t *testing.T) {
	p := ma78New(t, 4096, 65536)
	r, _ := p.init(t, 3*time.Millisecond)
	r.aux, r.auxID = ma78Mat()
	o := &ncNumcoreObject{Aux: []ncNumcoreID{r.auxID}}
	s := ncNumcore_newSession(r, 4<<20)
	for _, kind := range []string{"resolver", "aux"} {
		g := sync.WaitGroup{}
		gate := make(chan struct{})
		for range 16 {
			g.Go(func() {
				<-gate
				if kind == "resolver" {
					got, e := s.stored(context.Background(), r.id)
					if e != nil || got.Obj.FileSHA != r.id {
						t.Errorf("resolve %v", e)
					}
				} else {
					got, e := s.imatrix(context.Background(), o, 0, "probe", 64)
					if e != nil || len(got) != 64 || got[63] != 1 {
						t.Errorf("aux %v", e)
					}
				}
			})
		}
		close(gate)
		g.Wait()
	}
	fmt.Printf("ma78-lookups concurrent=16 resolver=%d aux=%d\n", r.reads.Load(), r.auxReads.Load())
	if os.Getenv("MA78_REQUIRE_JOIN") == "1" && (r.reads.Load() != 1 || r.auxReads.Load() != 1) {
		t.Fatal("duplicate lookup")
	}
}
func BenchmarkMA78Overlap(b *testing.B) {
	for _, tw := range []int64{4096, 16384, 65536} {
		p := ma78New(b, tw, 65536)
		for _, w := range []int{1, 4, 8} {
			r, c := p.init(b, 0)
			b.Run(fmt.Sprintf("%d/%d", tw, w), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(p.raw)))
				for b.Loop() {
					if _, e := p.target.DecodeTo(context.Background(), io.Discard, r, ncNumcoreDecOpts{Workers: w, CacheBytes: 8 << 20}); e != nil {
						b.Fatal(e)
					}
				}
				b.ReportMetric(float64(c.calls.Load())/float64(b.N), "baseRead/op")
				b.ReportMetric(float64(c.n.Load())/float64(b.N), "baseBytes/op")
				b.ReportMetric(float64(r.reads.Load())/float64(b.N), "opens/op")
			})
		}
	}
}

func TestMA78Permutations(t *testing.T) {
	// Real compatibility bf16 payloads are re-viewed with deterministic
	// shaped geometry; compare every row against the original permutation.
	p, _, _, _, _ := ma78Actual(t)
	ctx := context.Background()
	for _, g := range [][2]int64{{512, 488}, {64, 700}, {130, 100}, {48, 257}} {
		raw := p[:g[0]*g[1]*2]
		for _, heads := range []uint16{0, 1, 2, 4, 7, 16} {
			reader := &ma78Read{p: raw}
			l := &ncNumcoreLayout{Size: int64(len(raw)), T: []ncNumcoreTensor{{DT: ncNumcoreDBF16, Len: int64(len(raw)), Cols: g[1]}}}
			src := ncNumcoreRawSource{L: l, R: reader}
			for _, kind := range []uint8{0, 1, 2} {
				ref := ncNumcoreRef{TIdx: 0, Perm: ncNumcorePermHint{Kind: kind, Heads: heads}}
				for _, span := range [][2]int64{{0, 1}, {1, 5}, {2, 23}, {0, g[0]}, {g[0] - 3, g[0]}, {g[0], g[0]}} {
					reader.reset()
					b, e := ncNumcore_readRef(ctx, src, &ref, span[0]*g[1], int((span[1]-span[0])*g[1]), ncNumcoreDBF16, false)
					if e != nil {
						t.Fatal(e)
					}
					rb := g[1] * 2
					for k := span[0]; k < span[1]; k++ {
						r := ref.Perm.srcRow(k, g[0])
						j := k - span[0]
						if !bytes.Equal(b.Data[j*rb:(j+1)*rb], raw[r*rb:(r+1)*rb]) {
							t.Fatal("permutation differs", g, heads, kind, span, k)
						}
					}
					if kind == 1 && heads == 4 && span[0] == 0 && span[1] == g[0] {
						fmt.Printf("ma78-perm rows=%d cols=%d heads=%d calls=%d bytes=%d\n", g[0], g[1], heads, reader.calls.Load(), reader.n.Load())
					}
				}
			}
		}
	}
}
