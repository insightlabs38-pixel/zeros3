package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func lr651Tar(t *testing.T, p string) map[string][]byte {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	out := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || h.Typeflag != tar.TypeReg || h.Size < 16<<10 || h.Size > 512<<10 {
			continue
		}
		ext := filepath.Ext(name)
		if ext != ".c" && ext != ".h" && ext != ".md" && ext != ".txt" && ext != ".js" {
			continue
		}
		b, e := io.ReadAll(tr)
		if e != nil || int64(len(b)) != h.Size {
			t.Fatalf("fixture %q %v %d", name, e, len(b))
		}
		out[name] = b
	}
	return out
}
func TestLR651SampleAndMinimumProbe(t *testing.T) {
	root := os.Getenv("LR631_CORPUS")
	for _, family := range []string{"curl", "nginx", "zstd"} {
		inputs, e := filepath.Glob(filepath.Join(root, family+"-*.tar.gz"))
		if e != nil || len(inputs) != 4 {
			t.Fatal("pinned release family required", family, e)
		}
		src := lr651Tar(t, inputs[2])
		old := lr651Tar(t, inputs[1])
		dst := lr651Tar(t, inputs[3])
		var names []string
		for k, b := range dst {
			if src[k] != nil && old[k] != nil && !bytes.Equal(src[k], b) {
				names = append(names, k)
			}
		}
		slices.SortFunc(names, func(a, b string) int {
			if len(dst[a]) != len(dst[b]) {
				return len(dst[b]) - len(dst[a])
			}
			return strings.Compare(a, b)
		})
		if len(names) < 2 {
			t.Fatalf("not enough changed plain files in %s (%d)", family, len(names))
		}
		for _, k := range names[:min(5, len(names))] {
			b, target := [][]byte{src[k], old[k]}, dst[k]
			p := dwDcoreDefaultParams()
			p.MaxAnchors = 1 << 17
			x, e := dwDcoreBuildIndex(b, p)
			if e != nil {
				t.Fatal(e)
			}
			lanes := []struct {
				name string
				run  func([]byte, int) []dwDcoreOp
			}{{"stock", x.MatchLocal}, {"near", x.lr651Near}, {"bucket", x.lr651Bucket}, {"both", x.lr651Both}, {"half", x.lr651Half}, {"quarter", x.lr651Quarter}}
			for _, loc := range []int{0, 32, 128} {
				stock := x.MatchLocal(target, loc)
				sum := sha256.Sum256(target)
				o := xdEncOpts{span: 32 << 10, resid: true, demote: true}
				orig, _, e := xdEncodeOpsPol(df16Srcs(b), xdFromDw(stock), target, sum, o)
				if e != nil {
					t.Fatal(e)
				}
				lengths := make([]int, len(lanes))
				times := make([][]int64, len(lanes))
				for i, l := range lanes {
					ops := l.run(target, loc)
					if i <= 3 && !reflect.DeepEqual(stock, ops) {
						t.Fatalf("exact mode changed ops file %s mode %s loc %d", k, l.name, loc)
					}
					enc, _, e := xdEncodeOpsPol(df16Srcs(b), xdFromDw(ops), target, sum, o)
					if e != nil {
						t.Fatal(e)
					}
					got, e := df16EngineDecode(enc, b)
					if e != nil || !bytes.Equal(got, target) {
						t.Fatalf("accepted trial didn't reproduce target: %s/%s %v", family, k, e)
					}
					if i <= 3 && !bytes.Equal(enc, orig) {
						t.Fatal("exact lane changed frame bytes")
					}
					lengths[i] = len(enc)
				}
				for rep := range 5 {
					for i := range lanes {
						j := (rep + i) % len(lanes)
						start := time.Now()
						var count int
						for range 6 {
							count += len(lanes[j].run(target, loc))
						}
						if count <= 0 {
							t.Fatal("no matcher output")
						}
						times[j] = append(times[j], time.Since(start).Nanoseconds()/6)
					}
				}
				for i, l := range lanes {
					slices.Sort(times[i])
					t.Logf("LR651 row family=%s file=%q target=%d locality=%d nbits=%d lane=%s envelope=%d ns=%d all=%s", family, k, len(target), loc, x.nbits, l.name, lengths[i], times[i][len(times[i])/2], fmt.Sprint(times[i]))
				}
			}
		}
	}
}
