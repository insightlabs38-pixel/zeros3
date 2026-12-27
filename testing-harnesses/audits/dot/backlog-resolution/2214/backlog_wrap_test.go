package flate

import (
	"bytes"
	"os"
	"runtime"
	"slices"
	"testing"
)

func cloneOfficial2214(e *fastEncL6) *fastEncL6 {
	v := *e
	v.hist = make([]byte, len(e.hist), cap(e.hist))
	copy(v.hist, e.hist)
	return &v
}
func cloneFrozen2214(e *f27FastEncL6) *f27FastEncL6 {
	v := *e
	v.hist = make([]byte, len(e.hist), cap(e.hist))
	copy(v.hist, e.hist)
	return &v
}
func shiftOfficial2214(e *fastEncL6, target int32) {
	delta := target - e.cur
	e.cur = target
	shift := func(x *tableEntry) {
		if x.offset != 0 {
			x.offset += delta
		}
	}
	for i := range e.table {
		shift(&e.table[i])
		shift(&e.bTable[i].cur)
		shift(&e.bTable[i].prev)
	}
}
func shiftFrozen2214(e *f27FastEncL6, target int32) {
	delta := target - e.cur
	e.cur = target
	shift := func(x *f27TableEntry) {
		if x.offset != 0 {
			x.offset += delta
		}
	}
	for i := range e.table {
		shift(&e.table[i])
		shift(&e.bTable[i].cur)
		shift(&e.bTable[i].prev)
	}
}
func equalOfficial2214(a, b *tokens) bool {
	return a.n == b.n && a.nFilled == b.nFilled && a.litHist == b.litHist && a.offHist == b.offHist && a.extraHist == b.extraHist && slices.Equal(a.tokens[:a.n], b.tokens[:b.n])
}
func TestBacklogFrozenGo127Wrap2214(t *testing.T) {
	if runtime.Version() != "go1.27.0" {
		t.Fatal(runtime.Version())
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", "/tmp/zs-resume/studies/2117/actual.h5"} {
		t.Run(p, func(t *testing.T) {
			b, e := os.ReadFile(p)
			must(e)
			b = b[:min(len(b), 20<<20)]
			orig := &fastEncL6{fastGen: fastGen{cur: maxStoreBlockSize}}
			model := &f27FastEncL6{f27FastGen: f27FastGen{cur: f27MaxStoreBlockSize}}
			var used, reset int
			for i := 0; i < len(b); i += maxStoreBlockSize {
				in := b[i:min(len(b), i+maxStoreBlockSize)]
				if len(in) < 128 {
					break
				}
				if i/maxStoreBlockSize%7 == 0 {
					// Controlled absolute-counter placement using actual live matcher state.
					// Translate every occupied offset by the same amount, preserving distance.
					for _, delta := range []int32{0, 32768, 65535} {
						normal := cloneOfficial2214(orig)
						shifted := cloneOfficial2214(orig)
						frozen := cloneFrozen2214(model)
						target := int32(bufferReset) + delta
						shiftOfficial2214(shifted, target)
						shiftFrozen2214(frozen, target)
						var a, c tokens
						var m f27Tokens
						normal.encode(&a, in)
						shifted.encode(&c, in)
						frozen.encode(&m, in)
						if !equalOfficial2214(&a, &c) || !tokensMatch2207(&c, &m) {
							t.Fatalf("wrap exact decisions boundary=%d delta=%d", i, delta)
						}
						x, e := capture2207(normal)
						must(e)
						y, e := capture2207(shifted)
						must(e)
						if !same2207(x, y) {
							t.Fatal("wrapped effective state differs")
						}
						if shifted.cur != frozen.cur || !bytes.Equal(shifted.hist, frozen.hist) {
							t.Fatal("frozen wrapped history")
						}
						for k := range shifted.table {
							if shifted.table[k].offset != frozen.table[k].offset || shifted.bTable[k].cur.offset != frozen.bTable[k].cur.offset || shifted.bTable[k].prev.offset != frozen.bTable[k].prev.offset {
								t.Fatal("frozen wrapped table")
							}
						}
						used++
					}
					// Reset clears active history, including when near the counter threshold.
					shifted := cloneOfficial2214(orig)
					frozen := cloneFrozen2214(model)
					shiftOfficial2214(shifted, bufferReset)
					shiftFrozen2214(frozen, f27BufferReset)
					shifted.reset()
					frozen.reset()
					fresh := &fastEncL6{fastGen: fastGen{cur: maxStoreBlockSize}}
					var a, c tokens
					var m f27Tokens
					fresh.encode(&a, in)
					shifted.encode(&c, in)
					frozen.encode(&m, in)
					if !equalOfficial2214(&a, &c) || !tokensMatch2207(&c, &m) {
						t.Fatal("reset exact actual input")
					}
					reset++
				}
				var a tokens
				var m f27Tokens
				orig.encode(&a, in)
				model.encode(&m, in)
				if !tokensMatch2207(&a, &m) {
					t.Fatal("ordinary sequential")
				}
			}
			t.Logf("actual corpus %s controlled counter translation cases=%d explicit reset cases=%d bytes=%d", p, used, reset, len(b))
		})
	}
}
