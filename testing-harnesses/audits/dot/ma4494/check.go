package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type ma4494Span struct {
	Variant string     `json:"variant"`
	Col     int        `json:"col"`
	Leaf    [][2]int64 `json:"leaf"`
	Shas    []string   `json:"shas"`
}
type ma4494Raw struct {
	bodies   map[[32]byte][]byte
	n, calls int64
}

func (s *ma4494Raw) Size(i [32]byte) (int64, error) {
	b, ok := s.bodies[i]
	if !ok {
		return 0, os.ErrNotExist
	}
	return int64(len(b)), nil
}
func (s *ma4494Raw) ReadAt(i [32]byte, b []byte, o int64) (int, error) {
	raw, ok := s.bodies[i]
	if !ok {
		return 0, os.ErrNotExist
	}
	n, e := bytes.NewReader(raw).ReadAt(b, o)
	s.n += int64(n)
	s.calls++
	return n, e
}
func ok4494(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestMA4494AuthenticatedConcatGeometry(t *testing.T) {
	f, e := os.Open(os.Getenv("MA4494_TRACE"))
	ok4494(t, e)
	defer f.Close()
	d := map[string][]ma4494Span{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var row ma4494Span
		ok4494(t, json.Unmarshal(sc.Bytes(), &row))
		d[row.Variant] = append(d[row.Variant], row)
	}
	ok4494(t, sc.Err())
	names := []string{"base", "update-single", "update-scattered", "append-tail"}
	files := map[string][]byte{}
	for _, name := range names {
		b, e := os.ReadFile(filepath.Join(os.Getenv("MA4494_FILES"), name+".vortex"))
		ok4494(t, e)
		files[name] = b
		rows := d[name]
		if len(rows) != 128 {
			t.Fatal("trace coverage", name, len(rows))
		}
		slices.SortFunc(rows, func(a, b ma4494Span) int {
			if a.Leaf[0][0] < b.Leaf[0][0] {
				return -1
			}
			if a.Leaf[0][0] > b.Leaf[0][0] {
				return 1
			}
			return 0
		})
	}
	for _, k := range []int64{0, 1024, 2048, 4096, 8192, 11264} {
		t.Run(fmt.Sprint(k), func(t *testing.T) {
			var base map[[32]byte][]byte
			var baseWire int
			for _, name := range names {
				raw := files[name]
				rows := d[name]
				body := map[[32]byte][]byte{}
				rep := &repObject{Kind: repKindConcat, Size: int64(len(raw))}
				add := func(a, z int64) {
					if a == z {
						return
					}
					if a < 0 || z < a || z > int64(len(raw)) {
						t.Fatal("member bounds", a, z)
					}
					b := raw[a:z]
					h := sha256.Sum256(b)
					body[h] = b
					rep.Members = append(rep.Members, repMember{Role: repStored, SHA: h, Size: z - a})
				}
				var off int64
				for _, row := range rows {
					a, z := row.Leaf[0][0], row.Leaf[0][1]
					if fmt.Sprintf("%x", sha256.Sum256(raw[a:z])) != row.Shas[0] {
						t.Fatal("witness identity", name, row.Col)
					}
					add(off, a)
					if k == 0 {
						add(a, z)
					} else {
						for i := a; i < z; i += k {
							add(i, min(i+k, z))
						}
					}
					off = z
				}
				add(off, int64(len(raw)))
				wire, e := rep.marshal()
				ok4494(t, e)
				id := sha256.Sum256(wire)
				rawSrc := &ma4494Raw{bodies: make(map[[32]byte][]byte, len(body)+1)}
				for h, p := range body {
					rawSrc.bodies[h] = p
				}
				rawSrc.bodies[id] = wire
				env := &repEnv{Src: rawSrc, Limits: repProdLimits}
				parsed, e := env.open(id)
				ok4494(t, e)
				var out bytes.Buffer
				n, h, e := env.reconstruct(id, &out)
				ok4494(t, e)
				if n != int64(len(raw)) || h != sha256.Sum256(raw) || !bytes.Equal(out.Bytes(), raw) {
					t.Fatal("whole concat differs", name, k)
				}
				var bytesRead, calls int64
				for _, p := range rows {
					a, z := p.Leaf[0][0], p.Leaf[0][1]
					n := min(z-a, 64)
					got, e := repRangeReader(parsed, a, n)
					ok4494(t, e)
					if got == nil {
						t.Fatal("range plan rejected")
					}
					out.Reset()
					rawSrc.n, rawSrc.calls = 0, 0
					ok4494(t, got(&out))
					if !bytes.Equal(out.Bytes(), raw[a:a+n]) {
						t.Fatal("header output", name, k, p.Col)
					}
					bytesRead += rawSrc.n
					calls += rawSrc.calls
				}
				if name == "base" {
					base = body
					baseWire = len(wire)
					continue
				}
				single, dual := len(wire), baseWire+len(wire)
				for _, b := range base {
					dual += len(b) + packRecordHeaderSize
				}
				for h, b := range body {
					single += len(b) + packRecordHeaderSize
					if _, ok := base[h]; !ok {
						dual += len(b) + packRecordHeaderSize
					}
				}
				t.Logf("MA4494 width=%d variant=%s refs=%d wire=%d exact_raw_packed_dual=%d exact_raw_current=%d header_source=%d header_calls=%d", k, name, len(rep.Members), len(wire), dual, single, bytesRead, calls)
			}
		})
	}
}
