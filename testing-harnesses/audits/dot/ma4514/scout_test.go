package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type counted4514 struct {
	io.ReaderAt
	n, reads int64
}

func (r *counted4514) ReadAt(b []byte, o int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(b, o)
	r.n += int64(n)
	r.reads++
	return n, e
}

type probe4514 struct {
	Variant string     `json:"variant"`
	Leaf    [][2]int64 `json:"leaf"`
}

func ok4514(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4514NativeLocator(t *testing.T) {
	q, e := os.Open(os.Getenv("MA4514_TRACE"))
	ok4514(t, e)
	defer q.Close()
	known := map[string][][2]int64{}
	sc := bufio.NewScanner(q)
	for sc.Scan() {
		var v probe4514
		ok4514(t, json.Unmarshal(sc.Bytes(), &v))
		known[v.Variant] = append(known[v.Variant], v.Leaf...)
	}
	ok4514(t, sc.Err())
	names := []string{"base", "update-single", "update-scattered", "append-tail"}
	for _, cohort := range []string{"MA4514_LAB", "MA4514_REAL"} {
		for j, n := range names {
			t.Run(cohort+"/"+n, func(t *testing.T) {
				b, e := os.ReadFile(filepath.Join(os.Getenv(cohort), n+".vortex"))
				ok4514(t, e)
				r := &counted4514{ReaderAt: bytes.NewReader(b)}
				seg, e := vx4514Locator(r, int64(len(b)))
				ok4514(t, e)
				want := 256
				if cohort == "MA4514_REAL" {
					want = []int{1275, 1275, 1278, 1277}[j]
				}
				if len(seg) != want || r.reads != 4 || r.n > 32<<10 {
					t.Fatal("unexpected native geometry", len(seg), want, r.reads, r.n)
				}
				ids := make(map[[2]int64]bool, len(seg))
				var last int64
				h := sha256.New()
				for _, x := range seg {
					if last > x.Lo {
						t.Fatal("out of order")
					}
					ids[[2]int64{x.Lo, x.Hi}] = true
					h.Write(b[last:x.Lo])
					h.Write(b[x.Lo:x.Hi])
					last = x.Hi
				}
				h.Write(b[last:])
				if !bytes.Equal(h.Sum(nil), func() []byte { x := sha256.Sum256(b); return x[:] }()) {
					t.Fatal("re-sliced file not byte exact")
				}
				witnesses := 0
				if cohort == "MA4514_LAB" {
					for _, x := range known[n] {
						if !ids[x] {
							t.Fatal("measured leaf missing", x)
						}
						witnesses++
					}
				}
				t.Logf("MA4514 cohort=%s name=%s segments=%d header_reads=%d source=%d matched_leaf=%d", cohort, n, len(seg), r.reads, r.n, witnesses)
				bad := bytes.Clone(b)
				bad[len(b)-8] = 2
				if _, e := vx4514Locator(bytes.NewReader(bad), int64(len(bad))); e == nil {
					t.Fatal("future version not refused")
				}
				if _, e := vx4514Locator(bytes.NewReader(b[:len(b)-1]), int64(len(b)-1)); e == nil {
					t.Fatal("truncation not refused")
				}
			})
		}
	}
}
