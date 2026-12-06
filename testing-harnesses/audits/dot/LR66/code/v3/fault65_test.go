package main

import (
	"bytes"
	"errors"
	"testing"
)

type lr65Fault struct {
	*bytes.Reader
	left int
}

func (r *lr65Fault) ReadAt(q []byte, off int64) (int, error) {
	r.left--
	if r.left == 0 {
		return 0, errors.New("LR65 basis receipt")
	}
	return r.Reader.ReadAt(q, off)
}
func TestLR65PartialRead(t *testing.T) {
	const n = 300
	base := make([]byte, n*800)
	var ops []xdOp
	for i := range n {
		j := i * 800
		base[j] = byte(i)
		res := make([]byte, 16)
		res[i%len(res)] = 17
		ops = append(ops, xdOp{tpos: 23 + int64(i*16), n: 16, base: 0, off: int64(j), res: res})
	}
	f := xdFrame{tpos: 23, span: n * 16}
	dense := &lr65Prog{inner: xdCompile(f, ops)}
	for _, fail := range []int{1, 32, 255, 256, 257, 269, 300, 301} {
		run := func(p lr65Plan) ([]byte, int, string) {
			dst := make([]byte, n*16)
			r := &lr65Fault{bytes.NewReader(base), fail}
			var x authExecState
			got, e := p.exec(&x, []authBody{r}, dst, 23)
			s := ""
			if e != nil {
				s = e.Error()
			}
			return dst[:got], got, s
		}
		v, g, e := run(dense)
		for mode := lr65List; mode <= lr65Adaptive; mode++ {
			for _, alt := range []lr65Plan{lr65Compile(f, ops, mode), lr65CompileFlat(f, ops, mode), lr65CompilePacked(f, ops), lr65CompileTiles(f, ops), lr65CompileCombo(f, ops, false), lr65CompileCombo(f, ops, true), lr66CompileFlatDirect(f, ops, false), lr66CompileFlatDirect(f, ops, true)} {
				b, n, s := run(alt)
				if n != g || s != e || !bytes.Equal(v, b) {
					t.Fatal(fail, mode, n, g, s, e)
				}
			}
		}
	}
}
