package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

type runBlock2293 struct {
	start, n int
	runs     []repIRRun
}
type collect2293 struct {
	blocks  []runBlock2293
	current runBlock2293
	lits    uint32
}

func (c *collect2293) BeginBlock(b *repDFBlock) error {
	c.current = runBlock2293{start: b.PlainOff}
	c.lits = 0
	return nil
}
func (c *collect2293) Token(t repDFToken) error {
	if t.IsLiteral() {
		c.lits++
	} else {
		c.current.runs = append(c.current.runs, repIRRun{Lits: c.lits, M: t})
		c.lits = 0
	}
	return nil
}
func (c *collect2293) StoredData(p []byte) error { c.lits += uint32(len(p)); return nil }
func (c *collect2293) EndBlock(b *repDFBlock, _ int) error {
	if c.lits > 0 {
		c.current.runs = append(c.current.runs, repIRRun{Lits: c.lits})
	}
	c.current.n = b.PlainLen
	c.blocks = append(c.blocks, c.current)
	return nil
}

type streamSink2293 struct {
	plain bytes.Buffer
	units [][]byte
}

func (s *streamSink2293) Plain(p []byte) error { _, e := s.plain.Write(p); return e }
func (s *streamSink2293) Unit(i int, p []byte) error {
	if i != len(s.units) {
		return fmt.Errorf("unit order")
	}
	s.units = append(s.units, bytes.Clone(p))
	return nil
}
func TestBacklogNativeRelay2293(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	for _, data := range []struct {
		name string
		p    []byte
	}{{"source", raw[:192<<10]}, {"ELF", elf[:192<<10]}, {"repeated", bytes.Repeat(raw[1000:1000+16384], 12)}} {
		t.Run(data.name, func(t *testing.T) {
			var buf bytes.Buffer
			cw, e := flate.NewWriter(&buf, 6)
			must(e)
			_, e = cw.Write(data.p)
			must(e)
			must(cw.Close())
			c := &collect2293{}
			res, e := repDFStreamParse(bytes.NewReader(buf.Bytes()), repDFNewWindow(32768), c, repDFOptions{MaxOutput: 1 << 20})
			must(e)
			if res.Plain != int64(len(data.p)) {
				t.Fatal("actual native parse")
			}
			for _, prof := range []uint8{0, 7} {
				var baseline [][]byte
				for rep := 0; rep < 3; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						start := time.Now()
						var outputs [][]byte
						var n, capn int
						for _, b := range c.blocks {
							if b.n == 0 || len(b.runs) == 0 {
								continue
							}
							p := repIRnewPredictor(data.p, prof)
							var out []byte
							if arm == 0 {
								out, e = p.stockEncode2293(b.runs, b.start, b.n, nil)
							} else {
								out, e = p.encodeUnit(b.runs, b.start, b.n, nil)
							}
							must(e)
							outputs = append(outputs, out)
							n += len(out)
							capn += cap(out)
						}
						elapsed := time.Since(start)
						runtime.ReadMemStats(&after)
						if len(outputs) == 0 {
							t.Fatal("no actual native predictor units")
						}
						if baseline == nil {
							baseline = outputs
						} else {
							if len(outputs) != len(baseline) {
								t.Fatal("unit count")
							}
							for i := range outputs {
								if !bytes.Equal(outputs[i], baseline[i]) {
									t.Fatal("unit wire mismatch", prof, i)
								}
							}
						}
						o := 0
						for _, b := range c.blocks {
							if b.n == 0 || len(b.runs) == 0 {
								continue
							}
							p := repIRnewPredictor(data.p, prof)
							runs, e := p.decodeUnit(outputs[o], b.start, b.n)
							must(e)
							if !slices.Equal(runs, b.runs) {
								t.Fatal("native replay", prof, o)
							}
							o++
						}
						t.Logf("profile=%d arm=%d rep=%d units=%d wire=%d retained_cap=%d alloc=%d wall=%s", prof, arm, rep, len(outputs), n, capn, after.TotalAlloc-before.TotalAlloc, elapsed)
					}
				}
			}
			var old *repIRStreamStats
			var oldSink *streamSink2293
			for _, workers := range []int{1, 3} {
				sink := &streamSink2293{}
				st, rest, e := repIREncodeStream(bytes.NewReader(buf.Bytes()), repIRStreamConfig{Target: 16384, Profile: 0, RestartHeaders: true, Workers: workers}, sink)
				must(e)
				if len(rest) != 0 || !bytes.Equal(sink.plain.Bytes(), data.p) {
					t.Fatal("actual full native semantic source")
				}
				if old == nil {
					old, oldSink = st, sink
				} else {
					if !bytes.Equal(st.Skeleton, old.Skeleton) || !bytes.Equal(st.RangeIndexData, old.RangeIndexData) || len(sink.units) != len(oldSink.units) {
						t.Fatal("worker layout")
					}
					for i := range sink.units {
						if !bytes.Equal(sink.units[i], oldSink.units[i]) {
							t.Fatal("worker wire unit", i)
						}
					}
				}
				var rebuilt bytes.Buffer
				must(repIRReconstructStream(&rebuilt, st.Skeleton, func(i int) ([]byte, error) { return sink.units[i], nil }, bytes.NewReader(sink.plain.Bytes()), repIRStreamDecodeOptions{Workers: workers}))
				if !bytes.Equal(rebuilt.Bytes(), buf.Bytes()) {
					t.Fatal("actual compressed reconstruction")
				}
				t.Logf("full workers=%d units=%d source=%x encoded=%x", workers, st.Units, sha256.Sum256(data.p), sha256.Sum256(rebuilt.Bytes()))
			}
		})
	}
}
