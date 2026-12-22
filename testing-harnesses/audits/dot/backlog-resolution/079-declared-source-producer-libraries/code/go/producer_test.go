package sourceproducer

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func check(t *testing.T, d string, r Receipt, want []byte) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(d, r.Data))
	sum := sha256.Sum256(want)
	if e != nil || !bytes.Equal(b, want) || r.Bytes != int64(len(want)) || r.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatal("producer bytes differ", e)
	}
	t.Logf("name=%s bytes=%d sha=%s", filepath.Base(d), len(b), r.SHA256)
}
func TestGoProducer(t *testing.T) {
	root := os.Getenv("ZEROS3_PRODUCER79_GO_OUT")
	if root == "" {
		root = t.TempDir()
	}
	for i, n := range []int{1, 7, 8, 8*16384 + 3, 65536, 3*65536 + 1} {
		p := rand.NewPCG(79, uint64(i))
		for range i + 1 {
			p.Uint64()
		}
		state, e := p.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		q := rand.NewPCG(0, 0)
		if e = q.UnmarshalBinary(state); e != nil {
			t.Fatal(e)
		}
		want := make([]byte, ((n+7)/8)*8)
		for off := 0; off < len(want); off += 8 {
			binary.LittleEndian.PutUint64(want[off:], q.Uint64())
		}
		d := filepath.Join(root, fmt.Sprintf("gopcg-%d", i))
		r, e := WritePCG(d, p, int64(n))
		if e != nil {
			t.Fatal(e)
		}
		check(t, d, r, want[:n])
		if p.Uint64() != q.Uint64() {
			t.Fatal("generator state diverged")
		}
		if _, e = WritePCG(d, p, int64(n)); e == nil {
			t.Fatal("existing output replaced")
		}
	}
	for _, w := range []int{1, 2, 4, 8} {
		for _, be := range []bool{false, true} {
			n := 20003
			v, step := ^uint64(0)-12, ^uint64(0)-30
			want := make([]byte, n*w)
			for i := 0; i < n; i++ {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], v)
				p := b[:w]
				if be {
					for j := 0; j < w; j++ {
						want[i*w+j] = p[w-j-1]
					}
				} else {
					copy(want[i*w:], p)
				}
				v += step
			}
			d := filepath.Join(root, fmt.Sprintf("go-affine-%d-%v", w, be))
			r, e := WriteAffine(d, int64(n), w, ^uint64(0)-12, ^uint64(0)-30, be)
			if e != nil {
				t.Fatal(e)
			}
			check(t, d, r, want)
		}
	}
}
