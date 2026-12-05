package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

type ma85Mem struct {
	objects  map[[32]byte][]byte
	calls, n atomic.Int64
}

func (m *ma85Mem) put(b []byte) [32]byte {
	id := sha256.Sum256(b)
	m.objects[id] = bytes.Clone(b)
	return id
}
func (m *ma85Mem) Size(id [32]byte) (int64, error) {
	b, ok := m.objects[id]
	if !ok {
		return 0, errRepMissing
	}
	return int64(len(b)), nil
}
func (m *ma85Mem) ReadAt(id [32]byte, p []byte, o int64) (int, error) {
	b, ok := m.objects[id]
	if !ok {
		return 0, errRepMissing
	}
	if o < 0 || o > int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[o:])
	m.calls.Add(1)
	m.n.Add(int64(n))
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
func ma85Data(t testing.TB, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA85_MODELS"), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func ma85Member(s *ma85Mem, b []byte) repMember {
	return repMember{Role: repStored, SHA: s.put(b), Size: int64(len(b))}
}
func ma85Marshal(t testing.TB, s *ma85Mem, r *repObject) [32]byte {
	t.Helper()
	out, e := r.marshal()
	if e != nil {
		t.Fatal(e)
	}
	return s.put(out)
}
func ma85Fixture(t testing.TB, data []byte, w, window int) (*repEnv, [32]byte, []byte) {
	t.Helper()
	size := len(data) / w * w
	base := bytes.Clone(data[:size])
	next := bytes.Clone(base)
	for i := 2; i < size; i += 83 {
		next[i] ^= byte(i>>3) + 43
	}
	res := bytes.Clone(next)
	for i := range res {
		res[i] ^= base[i]
	}
	src := &ma85Mem{objects: map[[32]byte][]byte{}}
	c1 := &repObject{Kind: repKindModel, Size: int64(size), Members: []repMember{ma85Member(src, repMDPlaneChunks(base, w, window))}, Recipe: repMDBuildModelRecipe([]repMDModelOp{{Tag: repMDopPlanes, Res: 0, W: w, E: window}})}
	baseID := ma85Marshal(t, src, c1)
	header := []byte("unaligned header or exact untouched model framing")
	root := &repObject{Kind: repKindModel, Size: int64(len(header) + size*2), Members: []repMember{ma85Member(src, header), {Role: repDerived, Child: baseID, Size: int64(size), SHA: sha256.Sum256(base)}, ma85Member(src, repMDPlaneChunks(res, w, window))},
		Recipe: repMDBuildModelRecipe([]repMDModelOp{{Tag: repMDopCopy, M: 0}, {Tag: repMDopCopy, M: 1, Name: "base"}, {Tag: repMDopXORPlanes, Base: 1, Res: 2, W: w, E: window, Name: "target"}})}
	id := ma85Marshal(t, src, root)
	want := append(bytes.Clone(header), base...)
	want = append(want, next...)
	return &repEnv{Src: src, Limits: repProdLimits}, id, want
}
func TestMA85Ranges(t *testing.T) {
	cases := []struct {
		name   string
		w, win int
	}{{"gpt2.safetensors", 1, 4093}, {"gpt2.safetensors", 2, 4096}, {"gpt2.safetensors", 4, 4096}, {"story.gguf", 8, 4096}, {"story.gguf", 18, 113}, {"story.gguf", 144, 65}, {"story.gguf", 4096, 2}}
	for j, q := range cases {
		t.Run(fmt.Sprint(q.w), func(t *testing.T) {
			excerpt := ma85Data(t, q.name)
			env, id, want := ma85Fixture(t, excerpt, q.w, q.win)
			var out bytes.Buffer
			n, sum, e := env.reconstruct(id, &out)
			if e != nil || n != int64(len(want)) || !bytes.Equal(out.Bytes(), want) || sum != sha256.Sum256(want) {
				t.Fatalf("whole %d %v", n, e)
			}
			c, e := env.open(id)
			if e != nil {
				t.Fatal(e)
			}
			names, e := repMDModelNames(c)
			if e != nil || len(names) != 2 {
				t.Fatalf("names: %v %v", names, e)
			}
			qr := rand.New(rand.NewSource(int64(91 + j)))
			ns := names["target"]
			const trials = 58
			var wsteps, wmeta, wbytes int64
			for k := 0; k < trials; k++ {
				o := int64(qr.Intn(len(want) + 1))
				n := int64(qr.Intn(10099))
				if k < 12 {
					points := []int64{0, ns[0] - 2, ns[0], ns[0] + 1, ns[0] + int64(q.win*q.w) - 1, int64(len(want)) - 1}
					o = points[k%len(points)]
					lens := []int64{0, 1, 2, int64(q.w) + 1, int64(q.win*q.w) + 4, int64(len(want))}
					n = lens[k%len(lens)]
				}
				n = min(n, int64(len(want))-o)
				call := *c
				call.work = nil
				got, e := repMDReadModelRange(&call, o, n)
				if e != nil || !bytes.Equal(got, want[o:o+n]) {
					t.Fatalf("range[%d,%d] err=%v", o, n, e)
				}
				wsteps += call.work.steps.Load()
				wmeta += call.work.metadata.Load()
				wbytes += call.work.bytes.Load()
			}
			t.Logf("budget width=%d step=%d meta=%d bytes=%d", q.w, wsteps, wmeta, wbytes)
			src := env.Src.(*ma85Mem)
			t.Logf("width=%d window=%d whole=%d sha=%x recipe=%x ranges=%d reads=%d bytes=%d", q.w, q.win, len(want), sum, sha256.Sum256(c.Rep.Recipe), trials, src.calls.Load(), src.n.Load())
		})
	}
}
func TestMA85Stream(t *testing.T) {
	for _, name := range []string{"gpt2.safetensors", "story.gguf"} {
		raw := ma85Data(t, name)
		for _, width := range []int{1, 2, 4, 8, 18, 33, 144, 4096} {
			unit := len(raw) / width * width
			p := raw[:unit]
			for _, el := range []int{19, 301, 4096/width + 1} {
				r := &repModelPlaneReader{src: bytes.NewReader(p), width: width, elems: el, size: int64(len(p)), h: sha256.New()}
				got, e := io.ReadAll(r)
				want := repMDPlaneChunks(p, width, el)
				if e != nil || !bytes.Equal(got, want) || !bytes.Equal(r.h.Sum(nil), hashBytes(p)) {
					t.Fatalf("%s w=%d el=%d: %v", name, width, el, e)
				}
			}
		}
	}
}
func hashBytes(p []byte) []byte { d := sha256.Sum256(p); return d[:] }

type ma85Short struct{}

func (ma85Short) Write(p []byte) (int, error) { return len(p) - 1, nil }
func TestMA85ShortStream(t *testing.T) {
	p := ma85Data(t, "gpt2.safetensors")
	env, id, _ := ma85Fixture(t, p, 2, 4096)
	if _, _, e := env.reconstruct(id, ma85Short{}); !errors.Is(e, io.ErrShortWrite) {
		t.Fatalf("short writer returned %v", e)
	}
}
func BenchmarkMA85(b *testing.B) {
	p := ma85Data(b, "story.gguf")
	for _, w := range []int{1, 2, 4, 18, 144} {
		b.Run(fmt.Sprintf("stream%d", w), func(b *testing.B) {
			data := p[:len(p)/w*w]
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				r := &repModelPlaneReader{src: bytes.NewReader(data), width: w, elems: 262144 / w, size: int64(len(data)), h: sha256.New()}
				if _, e := io.Copy(io.Discard, r); e != nil {
					b.Fatal(e)
				}
			}
		})
		b.Run(fmt.Sprintf("range%d", w), func(b *testing.B) {
			env, id, _ := ma85Fixture(b, p, w, 4096)
			c, e := env.open(id)
			if e != nil {
				b.Fatal(e)
			}
			n := int64(49153)
			off := c.Rep.Size - n - 159
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				call := *c
				call.work = nil
				x, e := repMDReadModelRange(&call, off, n)
				if e != nil || int64(len(x)) != n {
					b.Fatalf("%d, %v", len(x), e)
				}
			}
		})
	}
	for _, total := range []int{220, 14000} {
		b.Run(fmt.Sprintf("expand%d", total), func(b *testing.B) {
			ops := make([]repMDModelOp, total)
			for i := range ops {
				ops[i] = repMDModelOp{Tag: repMDopCopy, M: 0, Name: fmt.Sprintf("model.layer.%05d.self_attn.q_proj.weight", i)}
			}
			r := &repObject{Kind: repKindModel, Members: []repMember{{Role: repStored}}, Recipe: repMDBuildModelRecipe(ops)}
			c := repCall{Rep: r}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if e := (repMDmodelDecoder{}).Expand(&c, nil); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
