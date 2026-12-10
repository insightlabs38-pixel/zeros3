package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
)

func TestMA851ExactStreamWidthAndFailureBoundaries(t *testing.T) {
	k := repStreamPiece
	failure := errors.New("normal producer could not finish")
	for _, n := range []int{1, 4096, 8193, k - 1, k, k + 17, 2*k + 721} {
		for _, hint := range []int{0, 1, max(1, n/2), n, n + 100} {
			for _, fail := range []bool{false, true} {
				data := bytes.Repeat([]byte{byte(n)}, n)
				do := func(h int) ([]int, []byte, error) {
					r := startRepStreamSized(&storeRepSource{}, func(w io.Writer) error {
						for pos := 0; pos < len(data); {
							end := min(pos+1391, len(data))
							if _, e := w.Write(data[pos:end]); e != nil {
								return e
							}
							pos = end
						}
						if fail {
							return failure
						}
						return nil
					}, int64(h))
					defer r.close()
					var widths []int
					var all []byte
					for {
						b, e := r.next()
						if e != nil {
							return widths, all, e
						}
						widths = append(widths, len(b))
						all = append(all, b...)
					}
				}
				a, b, e := do(0)
				x, y, f := do(hint)
				if !reflect.DeepEqual(a, x) || !bytes.Equal(b, y) || e != f {
					t.Fatalf("stream difference n=%d hint=%d fail=%v", n, hint, fail)
				}
				if fail && n < k && len(y) != 0 {
					t.Fatal("short failed proof became visible")
				}
			}
		}
	}
}
func TestMA851CancellationWithAFullQueue(t *testing.T) {
	r := startRepStreamSized(&storeRepSource{}, func(w io.Writer) error {
		for range 32 {
			if _, e := w.Write(make([]byte, repStreamPiece)); e != nil {
				return e
			}
		}
		return nil
	}, 32*repStreamPiece)
	if p, e := r.next(); e != nil || len(p) != repStreamPiece {
		t.Fatal("missing initial full piece")
	}
	r.close()
	if !errors.Is(r.err, errRepCanceled) {
		t.Fatal("the producer was not canceled")
	}
}
func ma851Cases(t testing.TB) []struct {
	name string
	kind repKind
	data []byte
} {
	g, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/git-ofs.pack")
	if e != nil {
		t.Fatal(e)
	}
	car := repTestBlocks(300, 3000, 17021)
	return []struct {
		name string
		kind repKind
		data []byte
	}{
		{"sqlite", repKindSQLite, repTestSQLite(300, 4096, 17022)},
		{"carv2", repKindCAR, repTestCARv2(repTestCAR(car), car)},
		{"git", repKindGit, g},
	}
}
func TestMA851NativeShortAndWholeProofs(t *testing.T) {
	l := newAuthLab(t)
	for _, z := range ma851Cases(t) {
		l.put(z.name, z.data)
		root, _, e := l.s.repConstructAt(l.man(z.name), nil, nil, 0, true)
		mustOK(t, e)
		src := l.s.newRepSource(root.Descs, nil)
		c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
		mustOK(t, e)
		if c.Rep.Kind != z.kind {
			t.Fatalf("wanted production kind %d, got %d", z.kind, c.Rep.Kind)
		}
		src.close()
		d := sha256.Sum256(z.data)
		mustOK(t, l.s.authPublish(&authRecord{SHA: d, Size: int64(len(z.data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
		for _, n := range []int{1, 4096, 65536, len(z.data)} {
			off := 0
			if n < len(z.data) {
				off = (len(z.data) - n) / 2
			}
			got := l.read(z.name, byteRange{int64(off), int64(off + n - 1)})
			if !bytes.Equal(got, z.data[off:off+n]) {
				t.Fatal(fmt.Sprintf("native %s %d-byte output differs", z.name, n))
			}
			t.Logf("MA851 %s n=%d receipt=%x", z.name, n, sha256.Sum256(got))
		}
	}
}
