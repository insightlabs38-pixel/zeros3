package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestBacklogNativePlaneModelWire3637(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	s.setRepMode(repModePrefer)
	must(s.CreateBucket("plane-model"))
	var chosen [2]planeSource3637
	for _, x := range actualPlaneSources3637(t) {
		i := 0
		if x.W == 4 {
			i = 1
		}
		if len(x.Data) > len(chosen[i].Data) {
			chosen[i] = x
		}
	}
	if chosen[0].W != 2 || chosen[1].W != 4 || len(chosen[0].Data) < 65536 || len(chosen[1].Data) < 65536 {
		t.Fatal("BF16/F32 actual source size")
	}
	selected := chosen[:]
	current := map[string][]byte{}
	checked := map[int]int{}
	for _, x := range selected {
		key := fmt.Sprintf("width-%d.safetensors", x.W)
		for rev := 0; rev < 3; rev++ {
			data := bytes.Clone(x.Data)
			for i := 0; i < rev; i++ {
				data[9+i*503] ^= byte(i + 1)
			}
			dt := "BF16"
			if x.W == 4 {
				dt = "F32"
			}
			header := fmt.Sprintf("{\"weights\":{\"dtype\":\"%s\",\"shape\":[%d],\"data_offsets\":[0,%d]}}", dt, len(data)/x.W, len(data))
			obj := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
			obj = append(obj, header...)
			obj = append(obj, data...)
			func() {
				defer s.beginOp()()
				ing, e := s.ingestStream(bytes.NewReader(obj), true, ingestOptions{size: int64(len(obj)), overlapFlush: true})
				must(e)
				_, e = s.commitIngested("plane-model", key, ing, "application/octet-stream", nil, putCondition{})
				must(e)
			}()
			entry, _, e := s.HeadObject("plane-model", key)
			must(e)
			r, e := s.loadRepRoot(entry.manifestUUID)
			must(e)
			src := s.newRepSource(r.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			c, e := env.open(r.Rep)
			must(e)
			if c.Rep.Kind != repKindModel {
				src.close()
				t.Fatal("native model representation not selected", key, rev, c.Rep.Kind)
			}
			var visit func(*repCall, []byte, int)
			visit = func(c *repCall, plain []byte, depth int) {
				if depth > repHardDepth {
					t.Fatal("model depth")
				}
				p, e := repMDparseModelRecipe(c.Rep)
				must(e)
				var at int64
				for _, op := range p.Ops {
					if at+op.Size > int64(len(plain)) {
						t.Fatal("native op coverage")
					}
					raw := plain[at : at+op.Size]
					switch op.Tag {
					case repMDopCopy:
						m := c.Rep.Members[op.M]
						if m.Role == repDerived {
							if sha256.Sum256(raw) != m.SHA {
								t.Fatal("derived tensor identity")
							}
							child, e := env.open(m.Child)
							must(e)
							if child.Rep.Kind != repKindModel {
								t.Fatal("unexpected derived model kind")
							}
							visit(child, raw, depth+1)
						}
					case repMDopPlanes, repMDopXORPlanes:
						residual := bytes.Clone(raw)
						if op.Tag == repMDopXORPlanes {
							base, e := c.member(op.Base)
							must(e)
							if len(base) != len(residual) {
								t.Fatal("native XOR size")
							}
							for i := range residual {
								residual[i] ^= base[i]
							}
						}
						expected := stockPlaneChunks3637(residual, op.W, op.E)
						actual, e := c.member(op.Res)
						must(e)
						if !bytes.Equal(expected, actual) {
							t.Fatal("actual native child model residual stock wire", key, rev, op.W, op.Tag)
						}
						checked[op.W]++
						if op.Tag == repMDopXORPlanes {
							checked[-op.W]++
						}
					}
					at += op.Size
				}
				if at != int64(len(plain)) {
					t.Fatal("native child coverage")
				}
			}
			visit(c, obj, 1)
			t.Logf("actual native width=%d rev=%d root=%x recipe=%x members=%d", x.W, rev, r.Rep, sha256.Sum256(c.Rep.Recipe), len(c.Rep.Members))
			src.close()
			current[key] = obj
		}
	}
	if checked[2] == 0 || checked[4] == 0 {
		t.Fatal("actual native plane op coverage", checked)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	s.setRepMode(repModePrefer)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal("native model deep", v)
	}
	for key, want := range current {
		_, sm, e := s.headServed("plane-model", key)
		must(e)
		for _, q := range [][2]int{{0, len(want)}, {1, 4097}, {len(want) / 2, min(len(want), len(want)/2+4096)}, {len(want) - 4097, len(want)}} {
			if q[0] < 0 || q[1] > len(want) {
				continue
			}
			got, e := s.readServedRange(sm, int64(q[0]), int64(q[1]))
			must(e)
			if !bytes.Equal(got, want[q[0]:q[1]]) {
				t.Fatal("native model exact read", key, q)
			}
		}
	}
	t.Logf("actual native model residual stock bytes checked width2=%d width4=%d xor2=%d xor4=%d", checked[2], checked[4], checked[-2], checked[-4])
}
