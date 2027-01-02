package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func key5654(t RDFTerm) string { return string(t.Kind) + t.String() }
func write5654(w io.Writer, s string) error {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(len(s)))
	if _, e := w.Write(b[:]); e != nil {
		return e
	}
	_, e := io.WriteString(w, s)
	return e
}
func read5654(r io.Reader) (string, error) {
	var b [4]byte
	if _, e := io.ReadFull(r, b[:]); e != nil {
		return "", e
	}
	n := binary.BigEndian.Uint32(b[:])
	if n == 0 || n > 1<<24 {
		return "", fmt.Errorf("length")
	}
	v := make([]byte, n)
	_, e := io.ReadFull(r, v)
	return string(v), e
}
func TestRDFNumericSortedLoad5654(t *testing.T) {
	source := os.Getenv("ZS_RDF5651_SOURCE")
	sorter := os.Getenv("ZS_RDF5651_SORTER")
	dir := t.TempDir()
	fixed := newUUIDv7()
	var expected volRef
	var expectedNote string
	for _, candidate := range []bool{false, true} {
		t.Run(fmt.Sprint(candidate), func(t *testing.T) {
			s, e := OpenStore(filepath.Join(dir, fmt.Sprintf("store%t", candidate)))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			r, e := s.rdfCreateAs(fixed, "actual external sorted RDF")
			if e != nil {
				t.Fatal(e)
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			var live uint64
			var named int
			gphLabObserve5654 = func(x *gphLoad) {
				var a runtime.MemStats
				runtime.ReadMemStats(&a)
				live = a.HeapAlloc
				named = len(x.named)
			}
			defer func() { gphLabObserve5654 = nil }()
			st := time.Now()
			var stageNs, graphNs int64
			var result *RecordsRoot
			var vertices, edges uint64
			if !candidate {
				f, e := os.Open(source)
				if e != nil {
					t.Fatal(e)
				}
				x, e := s.RDFLoad(t.Context(), r.ID, f, RDFLoadOptions{Expect: r.Gen, Memory: 96 << 20})
				f.Close()
				if e != nil || !x.Committed {
					t.Fatal("ordinary", e)
				}
				result = x.Root
				vertices = uint64(x.Terms)
				edges = x.Quads
				graphNs = time.Since(st).Nanoseconds()
				if named == 0 {
					t.Fatal("ordinary named map not exercised")
				}
			} else {
				// Fresh unscoped triple source. Existing head and named-graph contracts are separately tested.
				f, e := os.Open(source)
				if e != nil {
					t.Fatal(e)
				}
				reader, e := NewRDFReader(f, "nquads")
				if e != nil {
					t.Fatal(e)
				}
				spool := filepath.Join(dir, "terms")
				o, e := os.Create(spool)
				if e != nil {
					t.Fatal(e)
				}
				w := bufio.NewWriterSize(o, 1<<20)
				n := 0
				for {
					q, ok, e := reader.Next()
					if e != nil {
						t.Fatal(e)
					}
					if !ok {
						break
					}
					if q.G.Kind != 0 {
						t.Fatal("fresh triple source")
					}
					for _, v := range []RDFTerm{q.S, q.O} {
						if e = write5654(w, key5654(v)); e != nil {
							t.Fatal(e)
						}
					}
					n++
				}
				if n != 118337 {
					t.Fatal("row count")
				}
				if e = w.Flush(); e != nil {
					t.Fatal(e)
				}
				o.Close()
				f.Close()
				stage := filepath.Join(dir, "sorted")
				if e = os.Mkdir(stage, 0700); e != nil {
					t.Fatal(e)
				}
				cmd := exec.Command(sorter, spool, stage, "8388608")
				b, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatal(e, string(b))
				}
				t.Logf("%s", b)
				stageNs = time.Since(st).Nanoseconds()
				kf, e := os.Open(filepath.Join(stage, "enc-keys"))
				if e != nil {
					t.Fatal(e)
				}
				defer kf.Close()
				idf, e := os.Open(filepath.Join(stage, "enc-ids"))
				if e != nil {
					t.Fatal(e)
				}
				defer idf.Close()
				f, e = os.Open(source)
				if e != nil {
					t.Fatal(e)
				}
				defer f.Close()
				reader, e = NewRDFReader(f, "nquads")
				if e != nil {
					t.Fatal(e)
				}
				kr, ir := bufio.NewReaderSize(kf, 1<<20), bufio.NewReaderSize(idf, 1<<20)
				gs := time.Now()
				x, e := s.graphLoad(t.Context(), r.ID, func(x *gphLoad) (GraphSource, error) {
					if x.g.st.n[0] != 0 || x.g.st.n[1] != 0 || !x.g.def.rdf() {
						return nil, fmt.Errorf("fresh RDF head only")
					}
					d := x.g.def
					def := &gphDef{side: d.side, Labels: slices.Clone(d.Labels), Types: slices.Clone(d.Types)}
					if e := def.seal(); e != nil {
						return nil, e
					}
					x.g.def = def
					x.set = &rdfSet{gone: map[uint64]bool{}}
					x.resolvedLab5654 = true
					start := x.g.st.next[0]
					var n uint64
					done := false
					getid := func() (uint64, error) {
						var b [8]byte
						if _, e := io.ReadFull(ir, b[:]); e != nil {
							return 0, e
						}
						v := binary.BigEndian.Uint64(b[:])
						if v == 0 || v > n {
							return 0, fmt.Errorf("numeric endpoint range")
						}
						return start + v - 1, nil
					}
					return func() (*GraphItem, error) {
						if !done {
							k, e := read5654(kr)
							if e == nil {
								if len(k) < 2 {
									return nil, fmt.Errorf("term shape")
								}
								v, e := rdfTermText(k[1:])
								if e != nil || v.Kind != k[0] {
									return nil, fmt.Errorf("term decoding %v", e)
								}
								id := start + n
								n++
								var key string
								var label uint32
								var cells []TypedCell
								switch v.Kind {
								case rdfIRI:
									label = rdfIsIRI
									var long bool
									key, long = rdfKeyIRI(v.Value)
									if long {
										cells = rdfCells(def, v, true)
									}
								case rdfLiteral:
									label = rdfIsLiteral
									key = rdfKeyLiteral(v)
									cells = rdfCells(def, v, false)
								case rdfBlank:
									label = rdfIsBlank
								default:
									return nil, fmt.Errorf("term kind")
								}
								return &GraphItem{Vertex: &GraphElement{ID: &id, Key: key, Labels: &[]string{rdfLabels[label-1]}, Set: cells}}, nil
							}
							if e != io.EOF {
								return nil, e
							}
							done = true
						}
						q, ok, e := reader.Next()
						if e != nil {
							return nil, e
						}
						if !ok {
							if _, e = ir.Peek(1); e != io.EOF {
								return nil, fmt.Errorf("unused ids")
							}
							return nil, nil
						}
						a, e := getid()
						if e != nil {
							return nil, e
						}
						b, e := getid()
						if e != nil {
							return nil, e
						}
						if q.G.Kind != 0 {
							return nil, fmt.Errorf("named graph outside fresh triple lab")
						}
						if _, ok := def.typ[q.P.Value]; !ok {
							if e = def.add(nil, []GraphType{rdfType(q.P.Value)}); e != nil {
								return nil, e
							}
						}
						return &GraphItem{Edge: &GraphElement{From: GraphID(a), To: GraphID(b), Type: q.P.Value}}, nil
					}, nil
				}, GraphLoadOptions{Expect: r.Gen, Memory: 96 << 20})
				graphNs = time.Since(gs).Nanoseconds()
				if e != nil || !x.Committed {
					t.Fatal("numeric RDF", e)
				}
				result = x.Root
				vertices = x.Vertices
				edges = x.Edges
				if named != 0 {
					t.Fatal("resolved map populated", named)
				}
			}
			runtime.ReadMemStats(&after)
			if vertices != 169870 || edges != 118337 {
				t.Fatal("actual source identity", vertices, edges)
			}
			p, e := s.GraphCheck(result.ID, result.Gen)
			if e != nil || p.Edges != edges || p.Vertices != vertices {
				t.Fatal("native proof", e)
			}
			if !candidate {
				expected = result.tree
				expectedNote = result.Note
			} else if expected != result.tree || expectedNote != result.Note {
				t.Fatal("native tree/state differs")
			}
			t.Logf("candidate%t nativeTree%v verts%d edges%d sourceEndNamed%d sourceEndHeap%d graphAllocPlusPrep%d stageNs%d graphNs%d totalNs%d exact", candidate, result.tree, vertices, edges, named, live, after.TotalAlloc-before.TotalAlloc, stageNs, graphNs, stageNs+graphNs)
		})
	}
}
